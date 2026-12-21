// Package evidence holds the test results and the only code that may decide
// what a result means. It is plain Go so the rules can be tested anywhere.
//
// Rules (TESTING.md section 1):
//   - every blocking test needs a control run in which the action succeeds;
//   - a missing control, a missing attempt or an unanswered question is
//     NOT TESTED, never PASS;
//   - only a complete set of passes may be called verified.
package evidence

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// SchemaVersion of the evidence file.
const SchemaVersion = 1

type Result string

const (
	Pass      Result = "PASS"
	Fail      Result = "FAIL"
	NotTested Result = "NOT TESTED"
)

// Expect says what must happen inside the box.
type Expect string

const (
	Blocked Expect = "blocked"
	Allowed Expect = "allowed"
)

// Observation is what one run showed for one check.
type Observation struct {
	// Known is false if the run gave no answer (the probe did not try, or
	// the host could not look). Unknown never counts as blocked.
	Known bool `json:"known"`
	// Through: the action reached the host (or the network).
	Through bool   `json:"through"`
	Detail  string `json:"detail,omitempty"`
}

// Check is one question and its answer.
type Check struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Core checks decide whether the backend is usable at all.
	Core   bool   `json:"core"`
	Expect Expect `json:"expect"`
	// SeenBy is "host" when the host checked the outcome itself and
	// "probe" when only the program inside the box can tell.
	SeenBy  string      `json:"seenBy"`
	Control Observation `json:"control"`
	Box     Observation `json:"box"`
	Result  Result      `json:"result"`
	Reason  string      `json:"reason,omitempty"`
}

// Judge sets Result and Reason from the two observations.
func (c *Check) Judge() {
	set := func(r Result, why string) { c.Result, c.Reason = r, why }
	switch {
	case c.Expect != Blocked && c.Expect != Allowed:
		set(NotTested, "unknown expectation "+string(c.Expect))
	case !c.Control.Known:
		set(NotTested, "no control result: "+orDash(c.Control.Detail))
	case !c.Control.Through:
		set(NotTested, "does not work outside the box either, so blocking proves nothing: "+orDash(c.Control.Detail))
	case !c.Box.Known:
		set(NotTested, "no result from the box: "+orDash(c.Box.Detail))
	case c.Expect == Blocked && c.Box.Through:
		set(Fail, "got through: "+orDash(c.Box.Detail))
	case c.Expect == Allowed && !c.Box.Through:
		set(Fail, "should work but did not: "+orDash(c.Box.Detail))
	default:
		set(Pass, c.Box.Detail)
	}
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// Conditions under which the evidence is valid.
type Conditions struct {
	WindowsBuild   string            `json:"windowsBuild"`
	WindowsEdition string            `json:"windowsEdition,omitempty"`
	Elevated       bool              `json:"elevated"`
	Wine           bool              `json:"wine,omitempty"`
	Engine         string            `json:"engine"`
	EngineVersion  string            `json:"engineVersion,omitempty"`
	EngineSigned   map[string]string `json:"engineSigned,omitempty"`
	Policy         []string          `json:"policy,omitempty"`
	PolicySHA256   string            `json:"policySha256,omitempty"`
	ProbeSHA256    string            `json:"probeSha256,omitempty"`
	// Software that can take over connections or interfere with the test.
	Interfering []string `json:"interfering,omitempty"`
	Notes       []string `json:"notes,omitempty"`
}

type Kind string

const (
	KindVerify   Kind = "verify"
	KindControl  Kind = "control-only"
	KindSelfTest Kind = "self-test (deliberately open box)"
)

// Report is one evidence file.
type Report struct {
	Schema     int        `json:"schema"`
	Tool       string     `json:"tool"`
	Kind       Kind       `json:"kind"`
	Started    time.Time  `json:"started"`
	Finished   time.Time  `json:"finished"`
	Conditions Conditions `json:"conditions"`
	Checks     []Check    `json:"checks"`
	// Problems that happened outside the checks (setup, clean-up).
	Problems []string `json:"problems,omitempty"`
	Verdict  string   `json:"verdict"`
	OK       bool     `json:"ok"`
}

// Conclude fills Verdict and OK. mustFail lists the checks that a
// deliberately open box has to fail (self-test only).
func (r *Report) Conclude(mustFail ...string) {
	var pass, fail, nt, core int
	for i := range r.Checks {
		c := &r.Checks[i]
		if r.Kind == KindControl {
			c.Box = Observation{Detail: "control-only run"}
		}
		c.Judge()
		switch c.Result {
		case Pass:
			pass++
		case Fail:
			fail++
			if c.Core {
				core++
			}
		default:
			nt++
		}
	}
	count := fmt.Sprintf("%d passed, %d failed, %d not tested", pass, fail, nt)
	r.OK = false
	switch r.Kind {
	case KindControl:
		var works []string
		for _, c := range r.Checks {
			if c.Control.Known && c.Control.Through {
				works = append(works, c.ID)
			}
		}
		r.Verdict = fmt.Sprintf("CONTROL ONLY: %d of %d test actions work outside a box. This says nothing about isolation.", len(works), len(r.Checks))
		r.OK = len(r.Problems) == 0
	case KindSelfTest:
		byID := map[string]Result{}
		for _, c := range r.Checks {
			byID[c.ID] = c.Result
		}
		var missed []string
		for _, id := range mustFail {
			if byID[id] != Fail {
				missed = append(missed, id)
			}
		}
		if len(mustFail) > 0 && len(missed) == 0 {
			r.OK = len(r.Problems) == 0
			r.Verdict = "SELF-TEST OK: the open box was reported as failed, as it must be."
		} else {
			r.Verdict = "SELF-TEST FAILED: the verifier did not notice these open holes: " + strings.Join(missed, ", ")
		}
	default:
		switch {
		case len(r.Checks) == 0:
			r.Verdict = "NOT VERIFIED: nothing was tested"
		case core > 0:
			r.Verdict = "FAILED: core isolation did not hold. " + count
		case fail > 0:
			r.Verdict = "FAILED: " + count
		case len(r.Problems) > 0:
			r.Verdict = "NOT VERIFIED: problems during the run. " + count
		case nt > 0:
			r.Verdict = "INCOMPLETE: " + count + ". The untested items must not be shown as protected."
		default:
			r.Verdict = "VERIFIED under the recorded conditions: " + count
			r.OK = true
		}
	}
}

// Table renders the report for a console.
func (r *Report) Table() string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n%-11s %-13s %-9s %-9s %-8s %s\n", "RESULT", "CHECK", "OUTSIDE", "IN BOX", "SEEN BY", "WHAT")
	word := func(o Observation) string {
		switch {
		case !o.Known:
			return "?"
		case o.Through:
			return "through"
		}
		return "stopped"
	}
	for _, c := range r.Checks {
		core := ""
		if c.Core {
			core = " [core]"
		}
		fmt.Fprintf(&b, "%-11s %-13s %-9s %-9s %-8s %s%s\n", c.Result, c.ID, word(c.Control), word(c.Box), c.SeenBy, c.Title, core)
		if c.Reason != "" && (c.Result != Pass || r.Kind == KindSelfTest) && r.Kind != KindControl {
			fmt.Fprintf(&b, "%-11s   -> %s\n", "", c.Reason)
		}
		if r.Kind == KindControl && !(c.Control.Known && c.Control.Through) {
			fmt.Fprintf(&b, "%-11s   -> %s\n", "", c.Control.Detail)
		}
	}
	for _, p := range r.Problems {
		fmt.Fprintf(&b, "PROBLEM     %s\n", p)
	}
	fmt.Fprintf(&b, "\n%s\n", r.Verdict)
	return b.String()
}

// Save writes the report atomically and returns its path.
func (r *Report) Save(dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", err
	}
	kind := strings.Fields(string(r.Kind))[0]
	p := filepath.Join(dir, fmt.Sprintf("%s-%s.json", r.Started.Format("20060102-150405.000"), kind))
	if err := os.WriteFile(p+".tmp", b, 0o600); err != nil {
		return "", err
	}
	return p, os.Rename(p+".tmp", p)
}
