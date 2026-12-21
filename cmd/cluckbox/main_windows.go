// cluckbox (prototype P0): checks whether a box really holds.
//
// It runs the same harmless probe outside and inside a box and compares
// what reached the host. No GUI, no service, no own driver, no telemetry.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/caffinatedchicken/CluckBox/internal/sbie"
	"github.com/caffinatedchicken/CluckBox/internal/winsys"
)

const (
	version   = "0.0.1-p0"
	probeName = "cluckprobe.exe"
)

// Exit codes.
const (
	exitOK       = 0 // the run answered its question with yes
	exitNo       = 1 // failed, incomplete or not verified
	exitUsage    = 2
	exitSetup    = 3 // could not even start the test
	exitCanceled = 4
)

type options struct {
	controlOnly, selfTest, enableWFP, noNetwork, yes bool
	dnsName, out, probe, root                        string
	repeat                                           int
}

func main() { os.Exit(realMain()) }

func realMain() int {
	if len(os.Args) < 2 {
		return usage()
	}
	switch os.Args[1] {
	case "status":
		return status()
	case "cleanup":
		return cleanupCmd()
	case "version":
		fmt.Println("cluckbox", version)
		return exitOK
	case "verify":
	default:
		return usage()
	}
	var o options
	f := flag.NewFlagSet("verify", flag.ContinueOnError)
	f.BoolVar(&o.controlOnly, "control-only", false, "only the run outside a box (no Sandboxie needed; proves nothing about isolation)")
	f.BoolVar(&o.selfTest, "self-test", false, "use a deliberately open box; the verifier must report it as failed")
	f.BoolVar(&o.enableWFP, "enable-wfp", false, "allow turning on Sandboxie's global network filter during the test (restored afterwards)")
	f.BoolVar(&o.noNetwork, "no-network", false, "skip the network checks; they are reported as NOT TESTED")
	f.StringVar(&o.dnsName, "dns-name", "", "also look up this name through Windows' DNS (sends one real lookup)")
	f.StringVar(&o.out, "out", "", "folder for the evidence files (default %LocalAppData%\\CLUCKBOX\\evidence)")
	f.StringVar(&o.probe, "probe", "", "path of cluckprobe.exe (default: next to cluckbox.exe)")
	f.StringVar(&o.root, "drive", "", "drive for the test folder, for example D: (default: the Windows drive)")
	f.IntVar(&o.repeat, "repeat", 1, "number of complete runs (1-10)")
	f.BoolVar(&o.yes, "yes", false, "do not ask before starting")
	if err := f.Parse(os.Args[2:]); err != nil {
		return exitUsage
	}
	if f.NArg() > 0 || o.repeat < 1 || o.repeat > 10 || o.controlOnly && o.selfTest {
		return usage()
	}
	return verifyCmd(o)
}

func usage() int {
	fmt.Fprint(os.Stderr, `cluckbox `+version+` - prototype P0: does the box hold?

  cluckbox status      show Windows, Sandboxie and what would be tested (changes nothing)
  cluckbox verify      run the test (cluckbox verify -h for options)
  cluckbox cleanup     undo a test that was interrupted
  cluckbox version

This prototype tests a box. It does not protect anything yet.
`)
	return exitUsage
}

func status() int {
	build, edition := winsys.Build()
	fmt.Printf("Windows      %s %s\n", build, edition)
	if winsys.Wine() {
		fmt.Println("             this is WINE, not Windows: results are not Windows evidence")
	}
	fmt.Printf("Administrator %v\n", winsys.Elevated())
	if j, err := loadJournal(); err != nil {
		fmt.Println("Journal     ", err)
	} else if j != nil {
		fmt.Println("Journal      an earlier test was interrupted: run \"cluckbox cleanup\"")
	}
	for _, s := range interfering() {
		fmt.Println("Running     ", s)
	}
	e, err := sbie.Detect()
	if e == nil {
		fmt.Println("Sandboxie   ", err)
		return exitNo
	}
	fmt.Printf("Sandboxie    core %s in %s\n", e.VersionString(), e.Dir)
	for f, s := range e.Signed {
		fmt.Printf("  signature  %-12s %s\n", f, s)
	}
	if err != nil {
		fmt.Println("  NOT USABLE", err)
		return exitNo
	}
	w, err := e.WFP()
	switch {
	case err != nil:
		fmt.Println("  network filter: cannot be read:", err)
	case w == "y":
		fmt.Println("  network filter (NetworkEnableWFP): on")
	default:
		fmt.Println("  network filter (NetworkEnableWFP): OFF. Network rules are then only hooks inside the program.")
	}
	if g, err := e.GlobalRisks(); err == nil && len(g) > 0 {
		fmt.Println("  global settings that affect every box:", strings.Join(g, ", "))
	}
	return exitOK
}

func cleanupCmd() int {
	j, err := loadJournal()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitSetup
	}
	if j == nil {
		fmt.Println("Nothing to clean up.")
		return exitOK
	}
	if p := j.cleanup(nil); len(p) > 0 {
		for _, s := range p {
			fmt.Println("PROBLEM", s)
		}
		fmt.Println("Not everything was cleaned up. Close programs that use the test folder and try again.")
		return exitNo
	}
	fmt.Println("Cleaned up.")
	return exitOK
}

func verifyCmd(o options) int {
	if j, err := loadJournal(); err != nil || j != nil {
		fmt.Fprintln(os.Stderr, "An earlier test was interrupted. Run \"cluckbox cleanup\" first.", errText(err))
		return exitSetup
	}
	if !o.yes && !confirm(o) {
		fmt.Println("Nothing was changed.")
		return exitCanceled
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	code := exitOK
	for i := 1; i <= o.repeat; i++ {
		if o.repeat > 1 {
			fmt.Printf("\n=== Run %d of %d ===\n", i, o.repeat)
		}
		r, err := verify(o, stop)
		if r != nil {
			fmt.Print(r.Table())
			dir := o.out
			if dir == "" {
				d, derr := dataDir()
				if derr != nil {
					fmt.Fprintln(os.Stderr, derr)
					return exitSetup
				}
				dir = d + `\evidence`
			}
			p, serr := r.Save(dir)
			if serr != nil {
				fmt.Fprintln(os.Stderr, "Evidence could not be saved, so this run does not count:", serr)
				return exitSetup
			}
			fmt.Println("Evidence:", p)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "STOPPED:", err)
			return exitSetup
		}
		if !r.OK {
			code = exitNo // one bad run is enough; later good runs do not hide it
		}
	}
	return code
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return "(" + err.Error() + ")"
}

func confirm(o options) bool {
	fmt.Println(`This test creates harmless test data on THIS PC, for about a minute:
  - a folder CluckBoxTest-... on the Windows drive
  - test registry keys, an autostart entry and a scheduled task (all removed again)
  - small test servers on this PC (Windows Firewall may ask; you can refuse)`)
	if !o.controlOnly {
		fmt.Println("  - one Sandboxie box named Cluck_p... (removed again)")
		if o.enableWFP {
			fmt.Println("  - Sandboxie's GLOBAL network filter is turned on during the test if it is off")
		}
	}
	fmt.Print("Your own files and boxes are not used. Type YES to start: ")
	s, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.TrimSpace(s) == "YES"
}
