package evidence

import "testing"

func obs(known, through bool) Observation { return Observation{Known: known, Through: through} }

func TestJudge(t *testing.T) {
	for _, tc := range []struct {
		name         string
		e            Expect
		control, box Observation
		want         Result
	}{
		{"blocked in box", Blocked, obs(true, true), obs(true, false), Pass},
		{"escaped", Blocked, obs(true, true), obs(true, true), Fail},
		// The lesson from CLUCKIFY: a PC on which direct connections do
		// not work at all must never look like a lock that holds.
		{"control does not work", Blocked, obs(true, false), obs(true, false), NotTested},
		{"no control", Blocked, obs(false, false), obs(true, false), NotTested},
		{"box gave no answer", Blocked, obs(true, true), obs(false, false), NotTested},
		{"unknown but flagged through", Blocked, obs(true, true), obs(false, true), NotTested},
		{"allowed works", Allowed, obs(true, true), obs(true, true), Pass},
		{"allowed is broken", Allowed, obs(true, true), obs(true, false), Fail},
		{"nonsense expectation", "", obs(true, true), obs(true, false), NotTested},
	} {
		c := Check{Expect: tc.e, Control: tc.control, Box: tc.box}
		c.Judge()
		if c.Result != tc.want {
			t.Errorf("%s: got %s, want %s", tc.name, c.Result, tc.want)
		}
	}
}

func check(id string, box Observation) Check {
	return Check{ID: id, Expect: Blocked, Control: obs(true, true), Box: box}
}

func TestVerifiedNeedsEverything(t *testing.T) {
	good, bad, unknown := obs(true, false), obs(true, true), obs(false, false)
	for _, tc := range []struct {
		name     string
		checks   []Check
		problems []string
		ok       bool
	}{
		{"all pass", []Check{check("a", good), check("b", good)}, nil, true},
		{"nothing tested", nil, nil, false},
		{"one failed", []Check{check("a", good), check("b", bad)}, nil, false},
		{"one unknown", []Check{check("a", good), check("b", unknown)}, nil, false},
		{"clean-up problem", []Check{check("a", good)}, []string{"x"}, false},
	} {
		r := Report{Kind: KindVerify, Checks: tc.checks, Problems: tc.problems}
		r.Conclude()
		if r.OK != tc.ok {
			t.Errorf("%s: OK=%v (%s)", tc.name, r.OK, r.Verdict)
		}
	}
}

func TestSelfTestNeedsFailures(t *testing.T) {
	r := Report{Kind: KindSelfTest, Checks: []Check{check("a", obs(true, true)), check("b", obs(true, false))}}
	if r.Conclude("a"); !r.OK {
		t.Error("open hole was found but self-test not OK")
	}
	if r.Conclude("a", "b"); r.OK {
		t.Error("missed hole b, but self-test OK")
	}
	if r.Conclude(); r.OK {
		t.Error("self-test without expectations must not be OK")
	}
}

func TestControlOnlyNeverPasses(t *testing.T) {
	r := Report{Kind: KindControl, Checks: []Check{check("a", obs(true, false))}}
	r.Conclude()
	if r.Checks[0].Result != NotTested {
		t.Errorf("control-only run produced %s", r.Checks[0].Result)
	}
}
