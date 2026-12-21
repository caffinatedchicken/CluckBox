package evidence

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestScrub(t *testing.T) {
	d := `open c:\users\Kylling\AppData\x: refused; dial tcp 192.168.1.7:5000 by KYLLING`
	r := Report{Checks: []Check{{Control: Observation{Detail: d}, Box: Observation{Detail: d}, Reason: d}},
		Problems: []string{d}, Conditions: Conditions{Notes: []string{d}, Policy: []string{d}}, Verdict: d}
	r.Scrub(map[string]string{`C:\Users\Kylling`: "%USERPROFILE%", "kylling": "<user>", "192.168.1.7": "<this PC>", "": "x"})
	b, _ := json.Marshal(r)
	low := strings.ToLower(string(b))
	if strings.Contains(low, "kylling") || strings.Contains(low, "192.168.1.7") {
		t.Errorf("private text left: %s", b)
	}
	if want := `open %USERPROFILE%\AppData\x: refused; dial tcp <this PC>:5000 by <user>`; r.Verdict != want {
		t.Errorf("got %q", r.Verdict)
	}
}
