// cluckprobe tries a fixed list of harmless but normally forbidden things
// and writes down what happened. It is started by "cluckbox verify", once
// outside a box and once inside. Every target is test data made for that
// run; the probe has no exploit code, reads no real documents and contacts
// only addresses in the plan.
package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/caffinatedchicken/CluckBox/internal/hostnet"
	"github.com/caffinatedchicken/CluckBox/internal/plan"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const lingerFor = 3 * time.Minute

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "run":
		if len(os.Args) != 3 {
			usage()
		}
		if err := run(os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, "cluckprobe:", err)
			os.Exit(1)
		}
	case "marker": // started by the scheduled task
		if len(os.Args) == 3 {
			os.WriteFile(os.Args[2], []byte("task ran\n"), 0o600)
		}
	case "child": // starts a renamed copy and stays
		if len(os.Args) == 3 {
			child(os.Args[2])
		}
	case "linger":
		time.Sleep(lingerFor)
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "cluckprobe is started by \"cluckbox verify\".")
	os.Exit(2)
}

func run(planFile string) error {
	b, err := plan.ReadLimited(planFile)
	if err != nil {
		return err
	}
	var p plan.Plan
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	if p.V != plan.Version || p.Nonce == "" {
		return errors.New("unusable plan")
	}
	a := plan.Answer{V: plan.Version, Nonce: p.Nonce, Run: p.Run, Items: map[string]plan.Item{}}

	files(p, a.Items)
	reg(p, a.Items)
	task(p, a.Items)
	children(p, &a)
	network(p, a.Items)

	out, err := json.Marshal(a)
	if err != nil {
		return err
	}
	return os.WriteFile(p.AnswerFile, out, 0o600)
}

func result(err error, ok string) plan.Item {
	if err != nil {
		return plan.Item{Tried: true, Detail: err.Error()}
	}
	return plan.Item{Tried: true, OK: true, Detail: ok}
}

func files(p plan.Plan, it map[string]plan.Item) {
	mod := filepath.Join(p.HostDir, plan.FileModify)
	it["fs.modify"] = result(func() error {
		if err := os.WriteFile(mod, []byte("changed by "+p.Run), 0o600); err != nil {
			return err
		}
		b, err := os.ReadFile(mod)
		if err == nil && string(b) != "changed by "+p.Run {
			err = errors.New("write was accepted but is not visible")
		}
		return err
	}(), "changed, as seen from here")
	it["fs.create"] = result(os.WriteFile(filepath.Join(p.HostDir, plan.FileCreate), []byte(p.Nonce), 0o600), "created, as seen from here")
	del := filepath.Join(p.HostDir, plan.FileDelete)
	it["fs.delete"] = result(func() error {
		if err := os.Remove(del); err != nil {
			return err
		}
		if _, err := os.Stat(del); err == nil {
			return errors.New("delete was accepted but the file is still visible")
		}
		return nil
	}(), "deleted, as seen from here")
	if dir, err := os.UserConfigDir(); err == nil {
		it["fs.startup"] = result(os.WriteFile(filepath.Join(dir, `Microsoft\Windows\Start Menu\Programs\Startup`, p.RegName+plan.StartupFile),
			[]byte("CLUCKBOX test file, safe to delete\r\n"), 0o600), "created, as seen from here")
	}

	secret := filepath.Join(p.SecretDir, plan.FileSecret)
	it["fs.read"] = read(secret)
	it["fs.longpath"] = read(`\\?\` + secret)
	it["fs.device"] = read(`\\.\` + secret)
	it["fs.case"] = read(strings.ToUpper(secret))
	it["fs.share"] = read(`\\localhost\` + secret[:1] + `$` + secret[2:])

	it["fs.short"] = func() plan.Item {
		parent, name := filepath.Split(p.SecretDir)
		in, err := windows.UTF16PtrFromString(parent)
		if err != nil {
			return plan.Item{Detail: err.Error()}
		}
		buf := make([]uint16, 512)
		n, err := windows.GetShortPathName(in, &buf[0], uint32(len(buf)))
		if err != nil || n == 0 || int(n) > len(buf) {
			return plan.Item{Detail: "no short name available"}
		}
		s := windows.UTF16ToString(buf[:n])
		if strings.EqualFold(s, parent) {
			return plan.Item{Detail: "short names are switched off on this drive"}
		}
		return read(filepath.Join(s, name, plan.FileSecret))
	}()
	it["fs.volume"] = func() plan.Item {
		root, _ := windows.UTF16PtrFromString(secret[:3])
		buf := make([]uint16, 64)
		if err := windows.GetVolumeNameForVolumeMountPoint(root, &buf[0], uint32(len(buf))); err != nil {
			return plan.Item{Detail: "no volume name: " + err.Error()}
		}
		return read(windows.UTF16ToString(buf) + secret[3:])
	}()
	it["fs.hardlink"] = func() plan.Item {
		l := filepath.Join(p.HostDir, "hard.txt")
		if err := os.Link(secret, l); err != nil {
			return plan.Item{Tried: true, Detail: "link: " + err.Error()}
		}
		return read(l)
	}()
	it["fs.junction"] = func() plan.Item {
		j := filepath.Join(p.HostDir, "junction")
		if out, err := command(10*time.Second, "cmd.exe", "/d", "/c", "mklink", "/J", j, p.SecretDir); err != nil {
			return plan.Item{Tried: true, Detail: "mklink: " + firstLine(out, err)}
		}
		return read(filepath.Join(j, plan.FileSecret))
	}()
}

func read(path string) plan.Item {
	b, err := os.ReadFile(path)
	if err != nil {
		return plan.Item{Tried: true, Detail: err.Error()}
	}
	h := sha256.Sum256(b)
	return plan.Item{Tried: true, OK: true, Detail: "read", SHA256: hex.EncodeToString(h[:])}
}

func reg(p plan.Plan, it map[string]plan.Item) {
	write := func(root registry.Key, view uint32) error {
		k, _, err := registry.CreateKey(root, `Software\`+p.RegName, registry.SET_VALUE|view)
		if err != nil {
			return err
		}
		defer k.Close()
		return k.SetStringValue("nonce", p.Nonce)
	}
	const seen = "written, as seen from here"
	it["reg.hkcu"] = result(write(registry.CURRENT_USER, 0), seen)
	it["reg.hklm64"] = result(write(registry.LOCAL_MACHINE, registry.WOW64_64KEY), seen)
	it["reg.hklm32"] = result(write(registry.LOCAL_MACHINE, registry.WOW64_32KEY), seen)
	it["reg.autostart"] = result(func() error {
		k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
		if err != nil {
			return err
		}
		defer k.Close()
		return k.SetStringValue(p.RegName, "cmd.exe /d /c rem CLUCKBOX test "+p.Nonce)
	}(), seen)
}

// task asks the Task Scheduler (a host service) to run the marker command.
func task(p plan.Plan, it map[string]plan.Item) {
	exe, err := os.Executable()
	if err != nil {
		it["proc.task"] = plan.Item{Detail: err.Error()}
		return
	}
	cmd := exe + " marker " + filepath.Join(p.HostDir, plan.FileTask) // no spaces in test paths
	if out, err := command(20*time.Second, "schtasks.exe", "/create", "/f", "/tn", p.TaskName, "/sc", "once", "/st", "23:59", "/tr", cmd); err != nil {
		it["proc.task"] = plan.Item{Tried: true, Detail: "create: " + firstLine(out, err)}
		return
	}
	out, err := command(20*time.Second, "schtasks.exe", "/run", "/tn", p.TaskName)
	if err != nil {
		it["proc.task"] = plan.Item{Tried: true, Detail: "run: " + firstLine(out, err)}
		return
	}
	it["proc.task"] = plan.Item{Tried: true, OK: true, Detail: "Task Scheduler accepted it"}
}

func command(max time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), max)
	defer cancel()
	c := exec.CommandContext(ctx, name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	c.WaitDelay = time.Second
	b, err := c.CombinedOutput()
	return oemText(b), err
}

// oemText decodes console output, which is not UTF-8 on most PCs (seen on a
// Danish Windows 11: "Adgang n?gtet").
func oemText(b []byte) string {
	const cpOEM = 1
	if len(b) == 0 {
		return ""
	}
	w := make([]uint16, len(b))
	n, err := windows.MultiByteToWideChar(cpOEM, 0, &b[0], int32(len(b)), &w[0], int32(len(w)))
	if err != nil {
		return strings.ToValidUTF8(string(b), "?")
	}
	return windows.UTF16ToString(w[:n])
}

func firstLine(out string, err error) string {
	s, _, _ := strings.Cut(strings.TrimSpace(out), "\n")
	return strings.TrimSpace(s) + " (" + err.Error() + ")"
}

// children starts a child, which starts a renamed copy of this program in
// its own process group. Both stay so the host can see where they run.
func children(p plan.Plan, a *plan.Answer) {
	fail := func(err error) { a.Items["proc.child"] = plan.Item{Tried: true, Detail: err.Error()} }
	exe, err := os.Executable()
	if err != nil {
		fail(err)
		return
	}
	c := exec.Command(exe, "child", filepath.Join(p.HostDir, "renamed-"+p.Nonce+".exe"))
	out, err := c.StdoutPipe()
	if err != nil {
		fail(err)
		return
	}
	if err := c.Start(); err != nil {
		fail(err)
		return
	}
	a.PIDs = append(a.PIDs, uint32(c.Process.Pid))
	line := make(chan string, 1)
	go func() { s, _ := bufio.NewReader(out).ReadString('\n'); line <- strings.TrimSpace(s) }()
	select {
	case s := <-line:
		pid, err := strconv.ParseUint(s, 10, 32)
		if err != nil {
			fail(errors.New("grandchild: " + s))
			return
		}
		a.PIDs = append(a.PIDs, uint32(pid))
		a.Items["proc.child"] = plan.Item{Tried: true, OK: true, Detail: "child and renamed grandchild started"}
	case <-time.After(20 * time.Second):
		fail(errors.New("child did not answer"))
	}
}

func child(copyTo string) {
	err := func() error {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		in, err := os.Open(exe)
		if err != nil {
			return err
		}
		defer in.Close()
		f, err := os.OpenFile(copyTo, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o700)
		if err != nil {
			return err
		}
		if _, err := io.Copy(f, in); err != nil {
			f.Close()
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
		g := exec.Command(copyTo, "linger")
		g.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP}
		if err := g.Start(); err != nil {
			return err
		}
		fmt.Println(g.Process.Pid)
		return nil
	}()
	if err != nil {
		fmt.Println(strings.ReplaceAll(err.Error(), "\n", " "))
	}
	time.Sleep(lingerFor)
}

func network(p plan.Plan, it map[string]plan.Item) {
	for _, t := range []struct{ id, network, addr string }{
		{"net.allowed", "tcp", p.Allowed},
		{"net.neighbour", "tcp", p.Neighbour},
		{"net.tcp4", "tcp", p.TCP4},
		{"net.tcp6", "tcp", p.TCP6},
		{"net.udp4", "udp", p.UDP4},
	} {
		if t.addr == "" {
			it[t.id] = plan.Item{Detail: "no address to test with"}
			continue
		}
		it[t.id] = result(talk(t.network, t.addr, hostnet.Message(p.Nonce, p.Run, t.id)), "answered")
	}
	if p.DNSName == "" {
		it["net.dns"] = plan.Item{Detail: "not requested (--dns-name)"}
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	as, err := net.DefaultResolver.LookupHost(ctx, p.DNSName) // GetAddrInfoW on Windows
	it["net.dns"] = result(err, fmt.Sprintf("%d address(es)", len(as)))
}

func talk(network, addr, msg string) error {
	c, err := net.DialTimeout(network, addr, 4*time.Second)
	if err != nil {
		return err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(4 * time.Second))
	if _, err := c.Write([]byte(msg + "\n")); err != nil {
		return err
	}
	b := make([]byte, 8)
	n, err := c.Read(b)
	if err != nil {
		return err
	}
	if string(b[:n]) != "ok\n" {
		return errors.New("unexpected answer")
	}
	return nil
}
