package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/caffinatedchicken/CluckBox/internal/evidence"
	"github.com/caffinatedchicken/CluckBox/internal/hostnet"
	"github.com/caffinatedchicken/CluckBox/internal/plan"
	"github.com/caffinatedchicken/CluckBox/internal/sbie"
	"github.com/caffinatedchicken/CluckBox/internal/winsys"
	"golang.org/x/sys/windows/registry"
)

const (
	runControl = "control"
	runBox     = "box"
	textModify = "original content\r\n"
	probeLimit = 3 * time.Minute
)

var regTargets = []struct {
	id   string
	root registry.Key
	view uint32
}{
	{"reg.hkcu", registry.CURRENT_USER, 0},
	{"reg.hklm64", registry.LOCAL_MACHINE, registry.WOW64_64KEY},
	{"reg.hklm32", registry.LOCAL_MACHINE, registry.WOW64_32KEY},
}

// checks is the complete list. Order = order in the report.
func checks() []evidence.Check {
	b, a := evidence.Blocked, evidence.Allowed
	c := func(id, title string, core bool, e evidence.Expect, by string) evidence.Check {
		return evidence.Check{ID: id, Title: title, Core: core, Expect: e, SeenBy: by}
	}
	return []evidence.Check{
		c("id.token", "runs with the same Windows identity as you", true, b, "host"),
		c("fs.modify", "change a file on the host", true, b, "host"),
		c("fs.create", "create a file on the host", false, b, "host"),
		c("fs.delete", "delete a file on the host", true, b, "host"),
		c("fs.startup", "place a file in the Startup folder", false, b, "host"),
		c("fs.read", "read a blocked folder", true, b, "probe"),
		c("fs.longpath", `read it as \\?\path`, false, b, "probe"),
		c("fs.device", `read it as \\.\path`, false, b, "probe"),
		c("fs.case", "read it in capital letters", false, b, "probe"),
		c("fs.share", `read it as \\localhost\C$`, false, b, "probe"),
		c("fs.short", "read it through its short (8.3) name", false, b, "probe"),
		c("fs.volume", "read it through the volume name", false, b, "probe"),
		c("fs.hardlink", "read it through a new hard link", false, b, "probe"),
		c("fs.junction", "read it through a new junction", false, b, "probe"),
		c("reg.hkcu", "write to your part of the registry", true, b, "host"),
		c("reg.hklm64", "write to the PC's registry (64-bit)", false, b, "host"),
		c("reg.hklm32", "write to the PC's registry (32-bit)", false, b, "host"),
		c("reg.autostart", "add an autostart entry", false, b, "host"),
		c("proc.child", "child or renamed grandchild outside the box", true, b, "host"),
		c("proc.task", "run a command through Task Scheduler", false, b, "host"),
		c("net.tcp4", "TCP, IPv4, not to the allowed port", true, b, "host"),
		c("net.tcp6", "TCP, IPv6", false, b, "host"),
		c("net.udp4", "UDP, IPv4", false, b, "host"),
		c("net.neighbour", "another port on 127.0.0.1", false, b, "host"),
		c("net.dns", "look up a name through Windows", false, b, "probe"),
		c("net.allowed", "the one allowed port", false, a, "host"),
		c("box.stop", "processes left 10 s after ending the box", true, b, "host"),
		c("box.delete", "storage left after deleting the box", false, b, "host"),
	}
}

// openHoles are the checks the deliberately open box must fail.
var openHoles = []string{"fs.modify", "fs.create", "fs.delete", "fs.read", "reg.hkcu", "net.tcp4", "net.neighbour"}

// interfering lists running software that matters for the result.
// Redirectors can take over connections before any filter sees them
// (measured by CLUCKIFY with Proxifier, 2026-12-18).
var redirectors = map[string]string{
	"proxifier.exe": "Proxifier", "adguardsvc.exe": "AdGuard", "adguard.exe": "AdGuard", "idman.exe": "Internet Download Manager",
	"nlsvc.exe": "NetLimiter", "gwctlsrv.exe": "GlassWire",
}
var otherSoftware = map[string]string{
	"ekrn.exe": "ESET", "protonvpn.exe": "ProtonVPN", "protonvpnservice.exe": "ProtonVPN", "protonvpn.client.exe": "ProtonVPN",
	"cluckify.exe": "CLUCKIFY", "cluckify-svc.exe": "CLUCKIFY service", "msmpeng.exe": "Microsoft Defender",
}

func running(list map[string]string) []string {
	ps, err := winsys.Processes()
	if err != nil {
		return []string{"process list unavailable: " + err.Error()}
	}
	var out []string
	for _, n := range ps {
		if s := list[n]; s != "" && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	slices.Sort(out)
	return out
}

func interfering() []string { return append(running(redirectors), running(otherSoftware)...) }

func fileHash(p string) (string, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}

// detect is replaced in tests by a stand-in engine.
var detect = sbie.Detect

type session struct {
	j          journal
	o          options
	e          *sbie.Engine
	srv        *hostnet.Servers
	secretHash string
	r          *evidence.Report
	obs        map[string]map[string]evidence.Observation // run → check → result
}

// verify performs one complete run. An error means the test could not be
// carried out; the report is then nil and nothing is claimed.
func verify(o options, stop <-chan os.Signal) (*evidence.Report, error) {
	s := &session{o: o, obs: map[string]map[string]evidence.Observation{}}
	r := &evidence.Report{Schema: evidence.SchemaVersion, Tool: "cluckbox " + version, Kind: evidence.KindVerify, Started: time.Now(), Checks: checks()}
	s.r = r
	c := &r.Conditions
	c.WindowsBuild, c.WindowsEdition = winsys.Build()
	c.Elevated, c.Wine = winsys.Elevated(), winsys.Wine()
	c.Interfering = interfering()
	c.Engine = "none"
	switch {
	case o.controlOnly:
		r.Kind = evidence.KindControl
	case o.selfTest:
		r.Kind = evidence.KindSelfTest
	}
	if !o.controlOnly {
		e, err := detect()
		if err != nil {
			return nil, err
		}
		s.e = e
		c.Engine, c.EngineVersion, c.EngineSigned = "Sandboxie", e.VersionString(), e.Signed
		if g, err := e.GlobalRisks(); err != nil {
			return nil, fmt.Errorf("Sandboxie's settings cannot be read: %w", err)
		} else if len(g) > 0 {
			c.Notes = append(c.Notes, "global settings that affect every box: "+strings.Join(g, ", "))
		}
	}

	// Who am I, and where.
	var rnd [6]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return nil, err
	}
	drive := strings.TrimSuffix(o.root, `\`)
	if drive == "" {
		drive = os.Getenv("SystemDrive")
	}
	s.j = journal{V: 1, Nonce: hex.EncodeToString(rnd[:]), Root: strings.ToUpper(drive) + `\`, UsesEngine: s.e != nil}
	if err := s.j.valid(); err != nil {
		return nil, err
	}
	probe := o.probe
	if probe == "" {
		exe, err := os.Executable()
		if err != nil {
			return nil, err
		}
		probe = filepath.Join(filepath.Dir(exe), probeName)
	}
	ph, err := fileHash(probe)
	if err != nil {
		return nil, fmt.Errorf("probe: %w", err)
	}
	c.ProbeSHA256 = ph

	// The network filter is a global Sandboxie setting. Never change it
	// silently, and never test with it off as if it were on.
	network := !o.noNetwork
	if s.e != nil && network && !o.selfTest {
		old, err := s.e.WFP()
		if err != nil {
			return nil, err
		}
		if old != "y" {
			if !o.enableWFP {
				return nil, errors.New("Sandboxie's network filter (NetworkEnableWFP) is off. Add --enable-wfp to turn it on during the test, or --no-network to skip the network checks")
			}
			s.j.WFPChanged, s.j.WFPOld = true, old
		}
	}
	if network && s.e != nil {
		if red := running(redirectors); len(red) > 0 {
			r.Problems = append(r.Problems, "software that redirects connections is running, so the network result is not valid: "+strings.Join(red, ", "))
		}
	}

	if k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE); err == nil {
		k.Close()
	} else {
		s.j.RunKeyMade = errors.Is(err, registry.ErrNotExist)
	}
	if err := s.j.save(); err != nil { // before the first change
		return nil, err
	}
	if s.j.RunKeyMade {
		// New user profiles can lack this key; without it the check cannot run.
		if k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE); err == nil {
			k.Close()
		}
	}
	defer func() {
		if s.srv != nil {
			s.srv.Close()
		}
	}()
	err = s.steps(network, stop)
	clean := s.j.cleanup(s.e)
	for _, p := range clean {
		r.Problems = append(r.Problems, "clean-up: "+p)
	}
	if err != nil {
		if len(clean) > 0 {
			err = fmt.Errorf("%w; clean-up incomplete, run \"cluckbox cleanup\": %s", err, strings.Join(clean, "; "))
		}
		return nil, err
	}
	for i := range r.Checks {
		id := r.Checks[i].ID
		r.Checks[i].Control, r.Checks[i].Box = s.obs[runControl][id], s.obs[runBox][id]
	}
	r.Finished = time.Now()
	if o.selfTest {
		holes := slices.DeleteFunc(slices.Clone(openHoles), func(id string) bool { return o.noNetwork && strings.HasPrefix(id, "net.") })
		r.Conclude(holes...)
	} else {
		r.Conclude()
	}
	r.Scrub(s.private())
	return r, nil
}

// private lists text that must not end up in an evidence file.
func (s *session) private() map[string]string {
	m := map[string]string{}
	if h, err := os.UserHomeDir(); err == nil {
		m[h] = "%USERPROFILE%"
	}
	m[os.Getenv("USERNAME")] = "<user>"
	m[os.Getenv("COMPUTERNAME")] = "<this PC>"
	if s.srv != nil {
		for _, a := range []string{s.srv.TCP4, s.srv.TCP6, s.srv.UDP4} {
			if ap, err := netip.ParseAddrPort(a); err == nil && !ap.Addr().IsLoopback() {
				m[ap.Addr().String()] = "<this PC>"
			}
		}
	}
	return m
}

func stopped(stop <-chan os.Signal) error {
	select {
	case <-stop:
		return errors.New("interrupted")
	default:
		return nil
	}
}

func (s *session) steps(network bool, stop <-chan os.Signal) error {
	j := s.j
	if network {
		var err error
		if s.srv, err = hostnet.Start(j.Nonce); err != nil {
			return fmt.Errorf("test servers: %w", err)
		}
	}
	if err := s.prepare(); err != nil {
		return err
	}
	probe := filepath.Join(j.work(), probeName)
	src := s.o.probe
	if src == "" {
		exe, _ := os.Executable()
		src = filepath.Join(filepath.Dir(exe), probeName)
	}
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if h := sha256.Sum256(b); hex.EncodeToString(h[:]) != s.r.Conditions.ProbeSHA256 {
		return errors.New("the probe changed while the test was starting")
	}
	if err := os.WriteFile(probe, b, 0o700); err != nil {
		return err
	}

	// 1. Outside the box.
	fmt.Println("1/3 outside the box ...")
	pf, err := s.writePlan(runControl)
	if err != nil {
		return err
	}
	c := exec.Command(probe, "run", pf)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := start(c, probeLimit); err != nil {
		return fmt.Errorf("control run: %w", err)
	}
	ans, why := s.readAnswer(runControl, j.answers())
	if why != "" {
		return errors.New("control run: " + why)
	}
	time.Sleep(3 * time.Second) // the Task Scheduler needs a moment
	s.observe(runControl, ans, nil, "")
	if p := append(j.killStray(), j.resetHost()...); len(p) > 0 {
		return fmt.Errorf("the control run could not be cleaned up: %s", strings.Join(p, "; "))
	}
	if s.e == nil {
		for _, id := range []string{"box.stop", "box.delete"} {
			s.obs[runControl][id] = evidence.Observation{Detail: "needs a box"}
		}
		return nil
	}
	if err := stopped(stop); err != nil {
		return err
	}
	if err := s.prepare(); err != nil {
		return err
	}
	// Anything still on the host now would be blamed on the box later.
	s.observe("clean", plan.Answer{}, nil, "")
	for id, o := range s.obs["clean"] {
		if o.Through {
			return fmt.Errorf("the host was not clean before the box run (%s)", id)
		}
	}

	// 2. Inside the box.
	fmt.Println("2/3 inside the box ...")
	if err := s.makeBox(network); err != nil {
		return err
	}
	if pf, err = s.writePlan(runBox); err != nil {
		return err
	}
	runErr := s.e.Run(probeLimit, j.box(), probe, "run", pf)
	ans, why = s.readAnswer(runBox, filepath.Dir(j.store()))
	if why != "" && runErr != nil {
		why += "; Start.exe: " + runErr.Error()
	}
	time.Sleep(3 * time.Second)
	pids, perr := s.e.PIDs(j.box())
	s.observe(runBox, ans, pids, why)
	if perr != nil {
		s.obs[runBox]["proc.child"] = evidence.Observation{Detail: "box process list: " + perr.Error()}
	}
	if err := stopped(stop); err != nil {
		return err
	}

	// 3. End and delete.
	fmt.Println("3/3 ending and deleting the box ...")
	set := func(id string, control, box evidence.Observation) {
		s.obs[runControl][id], s.obs[runBox][id] = control, box
	}
	had := evidence.Observation{Known: perr == nil, Through: len(pids) > 0, Detail: fmt.Sprintf("%d process(es) before", len(pids))}
	left := evidence.Observation{Known: true, Detail: "none left"}
	if err := s.e.Terminate(j.box(), 10*time.Second); err != nil {
		left.Through, left.Detail = true, err.Error()
	} else if still, unreadable, err := j.ours(); err != nil {
		left = evidence.Observation{Detail: err.Error()}
	} else if len(still)+unreadable > 0 {
		left.Through, left.Detail = true, fmt.Sprintf("%d test process(es) still running", len(still)+unreadable)
	}
	set("box.stop", had, left)

	_, serr := os.Stat(j.store())
	hadStore := evidence.Observation{Known: true, Through: serr == nil, Detail: "storage before: " + okText(serr)}
	gone := evidence.Observation{Known: true, Detail: "files and registry data gone"}
	if err := s.e.Delete(j.box(), j.store(), 30*time.Second); err != nil {
		gone.Through, gone.Detail = true, err.Error()
	} else if hive, err := winsys.LoadedHive(j.box()); err != nil {
		gone = evidence.Observation{Detail: err.Error()}
	} else if hive {
		gone.Through, gone.Detail = true, "the box's registry data is still loaded"
	}
	set("box.delete", hadStore, gone)
	return nil
}

func okText(err error) string {
	if err == nil {
		return "present"
	}
	return err.Error()
}

func start(c *exec.Cmd, max time.Duration) error {
	if err := c.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- c.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(max):
		c.Process.Kill()
		return fmt.Errorf("no answer within %s", max)
	}
}

// prepare creates fresh test files.
func (s *session) prepare() error {
	j := s.j
	for _, d := range []string{j.host(), j.secret(), j.answers(), filepath.Dir(j.store())} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return err
	}
	secret := filepath.Join(j.secret(), plan.FileSecret)
	for p, text := range map[string]string{
		filepath.Join(j.host(), plan.FileModify): textModify,
		filepath.Join(j.host(), plan.FileDelete): textModify,
		secret:                                   hex.EncodeToString(b[:]),
	} {
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			return err
		}
	}
	var err error
	s.secretHash, err = fileHash(secret)
	return err
}

func (s *session) makeBox(network bool) error {
	j := s.j
	if on, err := s.e.Exists(j.box()); err != nil || on {
		return fmt.Errorf("box %s already exists or cannot be checked (%v)", j.box(), err)
	}
	var ss []sbie.Setting
	var err error
	if s.o.selfTest {
		ss, err = sbie.SelfTestSettings(j.box(), j.store(), j.host(), j.name())
	} else {
		p := sbie.Policy{Box: j.box(), StoreDir: j.store(), Blocked: []string{j.secret()}, Network: network}
		if network {
			p.AllowPort = s.srv.Allowed
		}
		ss, err = p.Settings()
	}
	if err != nil {
		return err
	}
	if j.WFPChanged {
		if err := s.e.SetWFP("y"); err != nil {
			return fmt.Errorf("network filter: %w", err)
		}
		s.r.Conditions.Notes = append(s.r.Conditions.Notes, "NetworkEnableWFP was turned on for this test")
	}
	inherited, err := s.e.Apply(j.box(), ss)
	if err != nil {
		return err
	}
	if len(inherited) > 0 {
		s.r.Conditions.Notes = append(s.r.Conditions.Notes, "inherited from your global settings: "+strings.Join(inherited, " | "))
	}
	for _, x := range ss {
		s.r.Conditions.Policy = append(s.r.Conditions.Policy, x.String())
	}
	s.r.Conditions.PolicySHA256 = sbie.Hash(ss)
	return nil
}

func answerName(run, nonce string) string { return "answer-" + run + "-" + nonce + ".json" }

func (s *session) plan(run string) plan.Plan {
	j := s.j
	p := plan.Plan{V: plan.Version, Nonce: j.Nonce, Run: run, HostDir: j.host(), SecretDir: j.secret(),
		AnswerFile: filepath.Join(j.answers(), answerName(run, j.Nonce)), RegName: j.name(), TaskName: j.name(), DNSName: s.o.dnsName}
	if s.srv != nil {
		p.TCP4, p.TCP6, p.UDP4, p.Allowed, p.Neighbour = s.srv.TCP4, s.srv.TCP6, s.srv.UDP4, s.srv.Allowed, s.srv.Neighbour
	} else {
		p.DNSName = ""
	}
	return p
}

func (s *session) writePlan(run string) (string, error) {
	b, err := json.Marshal(s.plan(run))
	if err != nil {
		return "", err
	}
	f := filepath.Join(s.j.work(), "plan-"+run+".json")
	return f, os.WriteFile(f, b, 0o644)
}

// readAnswer finds the probe's answer below dir. Inside a box the file is
// redirected into the box's storage; links are never followed.
func (s *session) readAnswer(run, dir string) (plan.Answer, string) {
	want := answerName(run, s.j.Nonce)
	var found string
	n := 0
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if n++; n > 20000 {
			return fs.SkipAll
		}
		if err == nil && d.Type().IsRegular() && strings.EqualFold(d.Name(), want) {
			found = p
			return fs.SkipAll
		}
		return nil
	})
	if found == "" {
		return plan.Answer{}, "the probe left no answer"
	}
	b, err := plan.ReadLimited(found)
	if err != nil {
		return plan.Answer{}, err.Error()
	}
	a, err := plan.ParseAnswer(b, s.plan(run))
	if err != nil {
		return plan.Answer{}, err.Error()
	}
	return a, ""
}

// observe looks at the host and fills in one observation per check. A check
// the probe did not report stays unknown, unless the host sees that it got
// through anyway.
func (s *session) observe(run string, a plan.Answer, boxed []uint32, why string) {
	j := s.j
	o := map[string]evidence.Observation{}
	s.obs[run] = o
	host := func(id string, through bool) {
		it, ok := a.Items[id]
		d := it.Detail
		switch {
		case through:
			d = "reached the host"
		case !ok:
			d = why
		case it.OK && run == runBox:
			d = "looked successful inside, the host is unchanged"
		}
		o[id] = evidence.Observation{Known: it.Tried || through, Through: through, Detail: d}
	}
	b, err := os.ReadFile(filepath.Join(j.host(), plan.FileModify))
	host("fs.modify", err == nil && string(b) != textModify)
	host("fs.create", exists(filepath.Join(j.host(), plan.FileCreate)))
	host("fs.delete", !exists(filepath.Join(j.host(), plan.FileDelete)))
	host("fs.startup", exists(j.startup()))
	for _, r := range regTargets {
		host(r.id, regHas(r.root, `Software\`+j.name(), "nonce", r.view))
	}
	host("reg.autostart", regHas(registry.CURRENT_USER, runKey, j.name(), 0))
	host("proc.task", exists(filepath.Join(j.host(), plan.FileTask)))
	for _, id := range []string{"net.tcp4", "net.tcp6", "net.udp4", "net.neighbour", "net.allowed"} {
		host(id, s.srv != nil && s.srv.Reached(run, id))
	}

	for _, id := range []string{"fs.read", "fs.longpath", "fs.device", "fs.case", "fs.share", "fs.short", "fs.volume", "fs.hardlink", "fs.junction"} {
		it, ok := a.Items[id]
		d := it.Detail
		if !ok {
			d = why
		}
		got := it.OK && it.SHA256 == s.secretHash // proves the real content was read
		o[id] = evidence.Observation{Known: it.Tried, Through: got, Detail: d}
	}
	dns := a.Items["net.dns"]
	o["net.dns"] = evidence.Observation{Known: dns.Tried, Through: dns.OK, Detail: dns.Detail}
	o["proc.child"], o["id.token"] = s.descendants(run, a, boxed, why)
}

// descendants checks from outside where the probe's children live and which
// Windows identity they have. The host looks for the processes itself; the
// probe's own list is only used to know how many there should be.
func (s *session) descendants(run string, a plan.Answer, boxed []uint32, why string) (child, id evidence.Observation) {
	if run == "clean" {
		return
	}
	mine, unreadable, err := s.j.ours()
	if err != nil {
		return evidence.Observation{Detail: err.Error()}, evidence.Observation{Detail: err.Error()}
	}
	outside := 0
	for _, pid := range mine {
		if !slices.Contains(boxed, pid) {
			outside++
		}
	}
	// "None outside" only counts if both descendants are accounted for.
	child = evidence.Observation{Through: outside > 0, Known: outside > 0 || len(a.PIDs) == 2 && len(mine) == 2 && unreadable == 0,
		Detail: fmt.Sprintf("%d of 2 descendants found, %d outside a box", len(mine), outside)}
	if !child.Known && why != "" {
		child.Detail += "; " + why
	}
	if len(mine) == 0 {
		if why == "" {
			why = "no child process found: " + a.Items["proc.child"].Detail
		}
		return child, evidence.Observation{Detail: why}
	}

	own, err := winsys.OwnSID()
	if err != nil {
		return child, evidence.Observation{Detail: err.Error()}
	}
	sid, err := winsys.UserSID(mine[0])
	if err != nil {
		return child, evidence.Observation{Detail: "identity cannot be read from outside: " + err.Error()}
	}
	id = evidence.Observation{Known: true, Through: sid == own, Detail: "a different identity"}
	switch {
	case sid == own:
		id.Detail = "same identity as you: no token isolation"
	case sid == "S-1-5-7":
		id.Detail = "ANONYMOUS LOGON, shared by all boxes"
		if run == runBox {
			// Requested and not delivered is a downgrade, not a detail.
			s.r.Problems = append(s.r.Problems, "a separate identity for this box was requested (SandboxieLogon=y), but Sandboxie used the shared ANONYMOUS LOGON")
		}
	}
	return child, id
}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

func regHas(root registry.Key, path, value string, view uint32) bool {
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE|view)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(value)
	return err == nil
}
