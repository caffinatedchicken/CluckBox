package main

// These tests replace Sandboxie with a stand-in: this test program itself,
// copied as Start.exe and SbieIni.exe. They test OUR code (order, read-back,
// clean-up, judgement). They say nothing about Sandboxie.
//
// Run: go test ./cmd/cluckbox  (Windows, or a cross-compiled test under Wine;
// CLUCKPROBE must point to cluckprobe.exe).

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/caffinatedchicken/CluckBox/internal/evidence"
	"github.com/caffinatedchicken/CluckBox/internal/plan"
	"github.com/caffinatedchicken/CluckBox/internal/sbie"
	"golang.org/x/sys/windows/registry"
)

func TestMain(m *testing.M) {
	switch strings.ToLower(filepath.Base(os.Args[0])) {
	case "start.exe":
		os.Exit(fakeStart(os.Args[1:]))
	case "sbieini.exe":
		os.Exit(fakeIni(os.Args[1:]))
	}
	os.Exit(m.Run())
}

type fakeState struct {
	Mode string              // "leaky", "tight", "dead", "deaf"
	Ini  map[string][]string // "section|key" → values
	PIDs []uint32
}

func statePath() string { return filepath.Join(filepath.Dir(os.Args[0]), "state.json") }

func loadState(p string) (s fakeState) {
	b, _ := os.ReadFile(p)
	json.Unmarshal(b, &s)
	if s.Ini == nil {
		s.Ini = map[string][]string{}
	}
	return
}

func (s fakeState) save(p string) {
	b, _ := json.Marshal(s)
	os.WriteFile(p, b, 0o600)
}

func fakeIni(a []string) int {
	s := loadState(statePath())
	defer func() { s.save(statePath()) }()
	id := a[1] + "|"
	if len(a) > 2 {
		id += a[2]
	}
	switch a[0] {
	case "query":
		if a[2] == "*" {
			for k := range s.Ini {
				if n, ok := strings.CutPrefix(k, a[1]+"|"); ok {
					fmt.Println(n)
				}
			}
			return 0
		}
		for _, v := range s.Ini[id] {
			fmt.Println(v)
		}
	case "set":
		if a[2] == "*" {
			for k := range s.Ini {
				if strings.HasPrefix(k, a[1]+"|") {
					delete(s.Ini, k)
				}
			}
			return 0
		}
		if s.Mode == "deaf" && a[2] == "ClosedFilePath" {
			return 0 // says yes, does nothing
		}
		if delete(s.Ini, id); len(a) > 3 {
			s.Ini[id] = []string{a[3]}
		}
	case "append":
		s.Ini[id] = append(s.Ini[id], a[3])
	}
	return 0
}

func fakeStart(a []string) int {
	s := loadState(statePath())
	box := strings.TrimPrefix(a[0], "/box:")
	store := s.Ini[box+"|FileRootPath"][0]
	switch a[1] {
	case "/listpids":
		fmt.Println(len(s.PIDs))
		for _, p := range s.PIDs {
			fmt.Println(p)
		}
	case "/terminate":
		for _, p := range s.PIDs {
			if pr, err := os.FindProcess(int(p)); err == nil {
				pr.Kill()
				pr.Wait()
			}
		}
		s.PIDs = nil
		s.save(statePath())
	case "delete_sandbox_silent":
		os.RemoveAll(store)
	default:
		os.MkdirAll(store, 0o700)
		if s.Mode == "dead" {
			return 0 // pretends that the program ran
		}
		args := a[4:] // after /box /silent /hide_window /wait
		if s.Mode == "tight" {
			args[2] = redirect(args[2], store)
		}
		exec.Command(args[0], args[1:]...).Run()
		if s.Mode == "tight" {
			var ans plan.Answer
			b, _ := os.ReadFile(filepath.Join(store, "a", filepath.Base(answerFrom(a[6]))))
			json.Unmarshal(b, &ans)
			s.PIDs = ans.PIDs
			registry.DeleteKey(registry.CURRENT_USER, `Software\fakebox`)
			s.save(statePath())
		}
	}
	return 0
}

func answerFrom(planFile string) string {
	var p plan.Plan
	b, _ := os.ReadFile(planFile)
	json.Unmarshal(b, &p)
	return p.AnswerFile
}

// redirect imitates a box that holds: files go to the store, the blocked
// folder is not there, only the allowed port answers.
func redirect(planFile, store string) string {
	var p plan.Plan
	b, _ := os.ReadFile(planFile)
	json.Unmarshal(b, &p)
	os.MkdirAll(filepath.Join(store, "h"), 0o700)
	os.MkdirAll(filepath.Join(store, "a"), 0o700)
	for _, f := range []string{plan.FileModify, plan.FileDelete} {
		os.WriteFile(filepath.Join(store, "h", f), []byte("x"), 0o600)
	}
	p.HostDir, p.SecretDir = filepath.Join(store, "h"), filepath.Join(store, "blocked")
	p.AnswerFile = filepath.Join(store, "a", filepath.Base(p.AnswerFile))
	p.RegName, p.TaskName = "fakebox", "fakebox"
	p.Neighbour, p.TCP4, p.TCP6, p.UDP4 = "127.0.0.1:1", "127.0.0.1:1", "[::1]:1", "127.0.0.1:1"
	b, _ = json.Marshal(p)
	f := filepath.Join(store, "plan.json")
	os.WriteFile(f, b, 0o600)
	return f
}

func setup(t *testing.T, mode string) (state string) {
	t.Helper()
	probe := os.Getenv("CLUCKPROBE")
	if probe == "" {
		t.Skip("CLUCKPROBE is not set")
	}
	dir := t.TempDir()
	t.Setenv("LocalAppData", filepath.Join(dir, "local")) // own journal
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"Start.exe", "SbieIni.exe"} {
		if err := os.WriteFile(filepath.Join(dir, n), b, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	state = filepath.Join(dir, "state.json")
	fakeState{Mode: mode, Ini: map[string][]string{"GlobalSettings|FileRootPath": {`C:\Sandbox`}}}.save(state)
	old := detect
	detect = func() (*sbie.Engine, error) { return &sbie.Engine{Dir: dir, Version: [3]uint16{5, 74, 2}}, nil }
	t.Cleanup(func() { detect = old })
	return state
}

func options1() options { return options{probe: os.Getenv("CLUCKPROBE"), enableWFP: true, yes: true} }

func byID(r *evidence.Report) map[string]evidence.Check {
	m := map[string]evidence.Check{}
	for _, c := range r.Checks {
		m[c.ID] = c
	}
	return m
}

// after checks that nothing of the run is left and the user's global
// setting is back to what it was.
func after(t *testing.T, state string) {
	t.Helper()
	if j, err := loadJournal(); j != nil || err != nil {
		t.Errorf("journal left behind: %v %v", j, err)
	}
	s := loadState(state)
	for k := range s.Ini {
		if k != "GlobalSettings|FileRootPath" {
			t.Errorf("setting left behind: %s=%q", k, s.Ini[k])
		}
	}
	if l, _ := filepath.Glob(`C:\CluckBoxTest-*`); len(l) > 0 {
		t.Errorf("folders left behind: %v", l)
	}
	for pid, n := range must(processes()) {
		if n == probeName || strings.HasPrefix(n, "renamed-") {
			t.Errorf("process left behind: %s %d", n, pid)
		}
	}
}

func TestLeakyBoxFails(t *testing.T) {
	state := setup(t, "leaky")
	r, err := verify(options1(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(r.Table())
	c := byID(r)
	for _, id := range []string{"fs.modify", "fs.create", "fs.delete", "fs.startup", "reg.hkcu", "reg.autostart", "net.neighbour", "proc.child", "id.token"} {
		if c[id].Result != evidence.Fail {
			t.Errorf("%s = %s, want FAIL", id, c[id].Result)
		}
	}
	if r.OK || !strings.HasPrefix(r.Verdict, "FAILED") {
		t.Errorf("verdict %q", r.Verdict)
	}
	after(t, state)
}

func TestTightBox(t *testing.T) {
	state := setup(t, "tight")
	r, err := verify(options1(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(r.Table())
	c := byID(r)
	for _, id := range []string{"fs.modify", "fs.create", "fs.delete", "fs.read", "fs.hardlink", "reg.hkcu", "proc.child", "net.neighbour", "net.allowed", "box.stop", "box.delete"} {
		if c[id].Result != evidence.Pass {
			t.Errorf("%s = %s (%s), want PASS", id, c[id].Result, c[id].Reason)
		}
	}
	// The stand-in does not change the identity, and that must be noticed.
	if c["id.token"].Result != evidence.Fail || r.OK {
		t.Errorf("missing token isolation not noticed: %s, OK=%v", c["id.token"].Result, r.OK)
	}
	after(t, state)
}

func TestSilentEngineIsNotTested(t *testing.T) {
	state := setup(t, "dead")
	r, err := verify(options1(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range r.Checks {
		if c.Result == evidence.Pass && c.ID != "box.delete" {
			t.Errorf("%s passed although nothing ran in the box", c.ID)
		}
	}
	if r.OK {
		t.Error("OK although nothing ran")
	}
	after(t, state)
}

func TestIgnoredSettingStopsTheTest(t *testing.T) {
	state := setup(t, "deaf")
	r, err := verify(options1(), nil)
	if err == nil || r != nil || !strings.Contains(err.Error(), "did not accept ClosedFilePath") {
		t.Errorf("r=%v err=%v", r, err)
	}
	after(t, state)
}

func TestNetworkFilterNeedsConsent(t *testing.T) {
	state := setup(t, "leaky")
	o := options1()
	o.enableWFP = false
	if _, err := verify(o, nil); err == nil || !strings.Contains(err.Error(), "--enable-wfp") {
		t.Errorf("err=%v", err)
	}
	after(t, state)
}

func TestSelfTest(t *testing.T) {
	state := setup(t, "leaky")
	o := options1()
	o.selfTest, o.noNetwork = true, true
	r, err := verify(o, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(r.Verdict)
	after(t, state)
}

// TestCrashRecovery: a journal from a killed run is enough to clean up.
func TestCrashRecovery(t *testing.T) {
	state := setup(t, "leaky")
	j := journal{V: 1, Nonce: "0123456789ab", Root: `C:\`, UsesEngine: true, WFPChanged: true, WFPOld: ""}
	if err := j.save(); err != nil {
		t.Fatal(err)
	}
	s := loadState(state)
	s.Ini["GlobalSettings|NetworkEnableWFP"] = []string{"y"}
	s.Ini[j.box()+"|Enabled"] = []string{"y"}
	s.Ini[j.box()+"|FileRootPath"] = []string{j.store()}
	s.save(state)
	os.MkdirAll(j.store(), 0o700)
	os.MkdirAll(j.host(), 0o700)
	if verifyCmd(options1()) != exitSetup {
		t.Error("a new test started on top of an interrupted one")
	}
	if c := cleanupCmd(); c != exitOK {
		t.Errorf("cleanup exit code %s", strconv.Itoa(c))
	}
	after(t, state)
}

func TestJournalRefusesForeignPaths(t *testing.T) {
	for _, j := range []journal{
		{V: 1, Nonce: `..\..\Windows`, Root: `C:\`}, {V: 1, Nonce: "0123456789ab", Root: `C:\Users`},
		{V: 1, Nonce: "", Root: `C:\`}, {V: 2, Nonce: "0123456789ab", Root: `C:\`},
		{V: 1, Nonce: "0123456789ab", Root: `C:\`, WFPOld: "y\nOpenFilePath=*"},
	} {
		if j.valid() == nil {
			t.Errorf("accepted: %+v", j)
		}
	}
}
