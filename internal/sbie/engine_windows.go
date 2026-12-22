package sbie

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/caffinatedchicken/CluckBox/internal/winsys"
)

// Engine is an installed Sandboxie.
type Engine struct {
	Dir     string
	Version [3]uint16
	Signed  map[string]string // file → "valid" or the error
}

func (e *Engine) VersionString() string {
	return fmt.Sprintf("%d.%d.%d", e.Version[0], e.Version[1], e.Version[2])
}

// Detect finds Sandboxie through its service entry and checks version and
// signatures. It changes nothing.
func Detect() (*Engine, error) {
	svc, err := winsys.ServiceImage("SbieSvc")
	if err != nil {
		return nil, errors.New("Sandboxie is not installed (service SbieSvc not found)")
	}
	e := &Engine{Dir: filepath.Dir(svc), Signed: map[string]string{}}
	var bad []string
	for _, f := range []string{"SbieSvc.exe", "SbieDrv.sys", "SbieDll.dll", "Start.exe", "SbieIni.exe"} {
		if err := winsys.CheckSignature(filepath.Join(e.Dir, f)); err != nil {
			e.Signed[f] = err.Error()
			bad = append(bad, f)
		} else {
			e.Signed[f] = "valid"
		}
	}
	if e.Version, err = winsys.FileVersion(svc); err != nil {
		return e, fmt.Errorf("cannot read Sandboxie's version: %w", err)
	}
	if len(bad) > 0 {
		return e, fmt.Errorf("no valid signature on: %s", strings.Join(bad, ", "))
	}
	if !VersionOK(e.Version) {
		return e, fmt.Errorf("Sandboxie core %s is too old; %d.%d.%d or newer is required (security fixes)", e.VersionString(), MinVersion[0], MinVersion[1], MinVersion[2])
	}
	return e, nil
}

func (e *Engine) run(max time.Duration, exe string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), max)
	defer cancel()
	c := exec.CommandContext(ctx, filepath.Join(e.Dir, exe), args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	c.WaitDelay = time.Second
	b, err := c.Output()
	if ctx.Err() != nil {
		return string(b), fmt.Errorf("%s did not finish within %s", exe, max)
	}
	return string(b), err
}

// Query reads a setting as the driver sees it (values of the section first,
// then values inherited from GlobalSettings).
func (e *Engine) Query(section, key string) ([]string, error) {
	out, err := e.run(15*time.Second, "SbieIni.exe", "query", section, key)
	if err != nil {
		return nil, err
	}
	var v []string
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			v = append(v, l)
		}
	}
	return v, nil
}

// Exists reports whether a section has any setting.
func (e *Engine) Exists(box string) (bool, error) {
	v, err := e.Query(box, "Enabled")
	return len(v) > 0, err
}

// Apply writes the settings and reads every one of them back. Exit codes
// are not proof, so only the read-back counts. inherited lists extra values
// that come from the user's global settings.
func (e *Engine) Apply(box string, ss []Setting) (inherited []string, err error) {
	byKey := map[string][]string{}
	var order []string
	for _, s := range ss {
		verb := "append"
		if len(byKey[s.Key]) == 0 {
			verb = "set"
			order = append(order, s.Key)
		}
		byKey[s.Key] = append(byKey[s.Key], s.Value)
		if _, err := e.run(15*time.Second, "SbieIni.exe", verb, box, s.Key, s.Value); err != nil {
			return nil, fmt.Errorf("write %s: %w", s, err)
		}
	}
	for _, k := range order {
		got, err := e.Query(box, k)
		if err != nil {
			return nil, fmt.Errorf("read back %s: %w", k, err)
		}
		want := byKey[k]
		if len(got) < len(want) || !slices.EqualFunc(got[:len(want)], want, strings.EqualFold) {
			return nil, fmt.Errorf("Sandboxie did not accept %s: wanted %q, it reports %q", k, want, got)
		}
		for _, x := range got[len(want):] {
			inherited = append(inherited, k+"="+x)
		}
	}
	return inherited, nil
}

// GlobalRisks lists global settings that open holes in every box or need a
// certificate. CLUCKBOX reports them and does not change them.
func (e *Engine) GlobalRisks() ([]string, error) {
	keys, err := e.Query("GlobalSettings", "*")
	if err != nil {
		return nil, err
	}
	var out []string
	for _, k := range keys {
		for _, bad := range slices.Concat(Holes, CertificateOnly) {
			if strings.EqualFold(k, bad) {
				out = append(out, k)
			}
		}
	}
	return out, nil
}

const wfpKey = "NetworkEnableWFP"

// WFP returns the global network filter setting ("" = never set = off).
func (e *Engine) WFP() (string, error) {
	v, err := e.Query("GlobalSettings", wfpKey)
	if err != nil || len(v) == 0 {
		return "", err
	}
	return strings.ToLower(v[0]), nil
}

// SetWFP writes the global network filter setting; "" removes it.
func (e *Engine) SetWFP(v string) error {
	args := []string{"set", "GlobalSettings", wfpKey}
	if v != "" {
		args = append(args, v)
	}
	if _, err := e.run(30*time.Second, "SbieIni.exe", args...); err != nil {
		return err
	}
	got, err := e.WFP()
	if err != nil {
		return err
	}
	if got != v {
		return fmt.Errorf("%s is %q, wanted %q", wfpKey, got, v)
	}
	return nil
}

// RemoveSection deletes the box's settings (not its files).
func (e *Engine) RemoveSection(box string) error {
	if !boxName.MatchString(box) {
		return fmt.Errorf("refusing to remove section %q", box)
	}
	if _, err := e.run(15*time.Second, "SbieIni.exe", "set", box, "*", ""); err != nil {
		return err
	}
	if on, err := e.Exists(box); err != nil || on {
		return fmt.Errorf("settings of %s are still there (%v)", box, err)
	}
	return nil
}

// Run starts a program in the box and waits for it. The exit code says
// little; callers check what the program left behind.
func (e *Engine) Run(max time.Duration, box string, args ...string) error {
	_, err := e.run(max, "Start.exe", append([]string{"/box:" + box, "/silent", "/hide_window", "/wait"}, args...)...)
	return err
}

// PIDs lists the box's processes in this Windows session.
func (e *Engine) PIDs(box string) ([]uint32, error) {
	out, err := e.run(15*time.Second, "Start.exe", "/box:"+box, "/listpids")
	if err != nil {
		return nil, err
	}
	return ParsePIDList([]byte(out))
}

// Terminate ends the box and succeeds only when its process list is empty.
func (e *Engine) Terminate(box string, max time.Duration) error {
	end := time.Now().Add(max)
	if _, err := e.run(max, "Start.exe", "/box:"+box, "/terminate"); err != nil {
		return err
	}
	for {
		p, err := e.PIDs(box)
		if err == nil && len(p) == 0 {
			return nil
		}
		if time.Now().After(end) {
			return fmt.Errorf("%d process(es) left after %s (%v)", len(p), max, err)
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// Delete removes the box's files and succeeds only when they are gone,
// including the "__Delete_" folder Sandboxie renames them to first.
func (e *Engine) Delete(box, store string, max time.Duration) error {
	if _, err := e.run(30*time.Second, "Start.exe", "/box:"+box, "delete_sandbox_silent"); err != nil {
		return err
	}
	end := time.Now().Add(max)
	for {
		left, err := os.ReadDir(filepath.Dir(store))
		if err == nil && len(left) == 0 || errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if time.Now().After(end) {
			if err != nil {
				return err
			}
			return fmt.Errorf("%q still there after %s", left[0].Name(), max)
		}
		time.Sleep(500 * time.Millisecond)
	}
}
