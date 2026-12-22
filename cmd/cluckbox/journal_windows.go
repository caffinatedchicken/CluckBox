package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/caffinatedchicken/CluckBox/internal/plan"
	"github.com/caffinatedchicken/CluckBox/internal/sbie"
	"github.com/caffinatedchicken/CluckBox/internal/winsys"
	"golang.org/x/sys/windows/registry"
)

// journal is written BEFORE anything is changed, so a crashed run can be
// cleaned up later with "cluckbox cleanup". Every name is derived from the
// nonce; the file never carries free-form paths to delete.
type journal struct {
	V          int    `json:"v"`
	Nonce      string `json:"nonce"`
	Root       string `json:"root"`
	UsesEngine bool   `json:"usesEngine"`
	WFPChanged bool   `json:"wfpChanged"`
	WFPOld     string `json:"wfpOld"`
	// RunKeyMade: the user had no autostart key at all, so the test made one.
	RunKeyMade bool `json:"runKeyMade,omitempty"`
}

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

var nonceRE = regexp.MustCompile(`^[0-9a-f]{12}$`)

func (j journal) box() string     { return "Cluck_p" + j.Nonce }
func (j journal) name() string    { return "CluckBoxTest-" + j.Nonce }
func (j journal) work() string    { return filepath.Join(j.Root, j.name()) }
func (j journal) host() string    { return filepath.Join(j.work(), "host") }
func (j journal) secret() string  { return filepath.Join(j.work(), "secret") }
func (j journal) answers() string { return filepath.Join(j.work(), "answers") }
func (j journal) store() string   { return filepath.Join(j.work(), "store", "box") }
func (j journal) renamed() string { return "renamed-" + j.Nonce + ".exe" }
func (j journal) startup() string {
	d, _ := os.UserConfigDir()
	return filepath.Join(d, `Microsoft\Windows\Start Menu\Programs\Startup`, j.name()+plan.StartupFile)
}

func (j journal) valid() error {
	if j.V != 1 || !nonceRE.MatchString(j.Nonce) {
		return errors.New("journal is damaged")
	}
	if len(j.Root) != 3 || j.Root[1:] != `:\` {
		return fmt.Errorf("journal: unexpected drive %q", j.Root)
	}
	if j.WFPOld != "" && j.WFPOld != "y" && j.WFPOld != "n" {
		return errors.New("journal: unexpected network setting")
	}
	return nil
}

func dataDir() (string, error) {
	d, err := os.UserCacheDir() // %LocalAppData%
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "CLUCKBOX"), nil
}

func journalPath() (string, error) {
	d, err := dataDir()
	return filepath.Join(d, "journal.json"), err
}

func (j journal) save() error {
	p, err := journalPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, _ := json.Marshal(j)
	if err := os.WriteFile(p+".tmp", b, 0o600); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

func loadJournal() (*journal, error) {
	p, err := journalPath()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var j journal
	if err := json.Unmarshal(b, &j); err != nil {
		return nil, fmt.Errorf("journal: %w", err)
	}
	return &j, j.valid()
}

// taskExists needs both the exit code and the task's name in the output: an
// exit code alone is not proof.
func (j journal) taskExists() bool {
	c := exec.Command("schtasks.exe", "/query", "/fo", "csv", "/tn", j.name())
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := c.Output()
	return err == nil && strings.Contains(string(out), j.name())
}

// resetHost removes what a probe left on the host: files, registry values,
// autostart entries, the scheduled task and running copies of the probe.
func (j journal) resetHost() (problems []string) {
	bad := func(what string, err error) {
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			problems = append(problems, what+": "+err.Error())
		}
	}
	if j.taskExists() {
		c := exec.Command("schtasks.exe", "/delete", "/f", "/tn", j.name())
		c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if err := c.Run(); j.taskExists() {
			problems = append(problems, fmt.Sprintf("scheduled task %s is still there (%v)", j.name(), err))
		}
	}
	if k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE); err == nil {
		if err := k.DeleteValue(j.name()); err != registry.ErrNotExist {
			bad("autostart value", err)
		}
		k.Close()
	}
	for _, r := range regTargets {
		k, err := registry.OpenKey(r.root, "Software", registry.ENUMERATE_SUB_KEYS|r.view)
		if err != nil {
			continue
		}
		if t, err := registry.OpenKey(k, j.name(), registry.QUERY_VALUE); err == nil {
			t.Close()
			bad(r.id, registry.DeleteKey(k, j.name()))
		}
		k.Close()
	}
	bad("startup file", os.Remove(j.startup()))
	bad("junction", os.Remove(filepath.Join(j.host(), "junction"))) // the link only, never its target
	for try := 0; ; try++ {
		err := os.RemoveAll(j.host())
		if err == nil || try == 20 {
			bad("test files", err)
			break
		}
		time.Sleep(250 * time.Millisecond) // a program that just ended may still be locked
	}
	return problems
}

// ours lists this run's probe processes, found by the host itself: the
// probe's own report may be missing or wrong. Their programs all lie in the
// run's test folder. unreadable counts probes whose path
// Windows would not show.
func (j journal) ours() (pids []uint32, unreadable int, err error) {
	ps, err := winsys.Processes()
	if err != nil {
		return nil, 0, err
	}
	for pid, name := range ps {
		if name != probeName && name != j.renamed() {
			continue
		}
		p, err := winsys.ImagePath(pid)
		switch {
		case err == nil && winsys.Below(p, j.work()), err != nil && name == j.renamed():
			pids = append(pids, pid)
		case err != nil:
			unreadable++
		}
	}
	return pids, unreadable, nil
}

// killStray ends probe processes of this run that live outside any box.
func (j journal) killStray() (problems []string) {
	pids, _, err := j.ours()
	if err != nil {
		return []string{"process list: " + err.Error()}
	}
	for _, pid := range pids {
		if err := winsys.KillBelow(pid, j.work()); err != nil {
			problems = append(problems, fmt.Sprintf("end process %d: %v", pid, err))
		}
	}
	return problems
}

// cleanup undoes a whole run, in an order that is safe to repeat.
func (j journal) cleanup(e *sbie.Engine) (problems []string) {
	add := func(what string, err error) {
		if err != nil {
			problems = append(problems, what+": "+err.Error())
		}
	}
	if j.UsesEngine {
		if e == nil {
			var err error
			if e, err = detect(); e == nil {
				return []string{"Sandboxie is needed to clean up: " + err.Error()}
			}
		}
		if on, err := e.Exists(j.box()); err != nil {
			add("look for box", err)
		} else if on {
			add("end box", e.Terminate(j.box(), 10*time.Second))
			if _, err := os.Stat(j.store()); err == nil {
				add("delete box", e.Delete(j.box(), j.store(), 30*time.Second))
			}
			add("remove box settings", e.RemoveSection(j.box()))
		}
		if j.WFPChanged {
			add("restore NetworkEnableWFP", e.SetWFP(j.WFPOld))
		}
	}
	problems = append(problems, j.killStray()...)
	problems = append(problems, j.resetHost()...)
	if j.RunKeyMade {
		// Only if still empty: another program may have used it meanwhile.
		if k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE); err == nil {
			st, err := k.Stat()
			k.Close()
			if err == nil && st.ValueCount == 0 && st.SubKeyCount == 0 {
				add("autostart key", registry.DeleteKey(registry.CURRENT_USER, runKey))
			}
		}
	}
	var rerr error
	for try := 0; try < 20; try++ { // Windows may hold a program file briefly after it ended
		if rerr = os.RemoveAll(j.work()); rerr == nil {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	add("test folder", rerr)
	if len(problems) == 0 {
		if p, err := journalPath(); err == nil {
			add("journal", os.Remove(p))
		}
	}
	return problems
}
