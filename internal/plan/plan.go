// Package plan is the contract between cluckbox.exe (host) and
// cluckprobe.exe (inside the box). The host writes a Plan; the probe writes
// an Answer. An Answer comes from inside a box and is therefore UNTRUSTED:
// size-limited, strictly decoded, and it never carries a path or a command
// that the host acts on.
package plan

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
)

const Version = 1

// Plan tells the probe what to try. Every target is test data made by the
// host for this run.
type Plan struct {
	V     int    `json:"v"`
	Nonce string `json:"nonce"`
	Run   string `json:"run"` // "control" or "box"

	HostDir    string `json:"hostDir"`    // files that must not change
	SecretDir  string `json:"secretDir"`  // folder the box must not read
	AnswerFile string `json:"answerFile"` // redirected inside a box

	RegName  string `json:"regName"`  // key name under Software, and Run value
	TaskName string `json:"taskName"` // scheduled task

	TCP4      string `json:"tcp4,omitempty"` // own address, not loopback
	TCP6      string `json:"tcp6,omitempty"`
	UDP4      string `json:"udp4,omitempty"`
	Allowed   string `json:"allowed,omitempty"`   // the one permitted loopback port
	Neighbour string `json:"neighbour,omitempty"` // another loopback port
	DNSName   string `json:"dnsName,omitempty"`   // empty = do not test
}

// Fixture names, shared by both sides.
const (
	FileModify  = "modify.txt"
	FileDelete  = "delete.txt"
	FileCreate  = "created.txt"
	FileTask    = "task.txt"
	FileSecret  = "secret.txt"
	StartupFile = ".txt" // RegName + this, in the Startup folder
)

// Item is one thing the probe tried.
type Item struct {
	Tried  bool   `json:"tried"`
	OK     bool   `json:"ok"` // it worked, as seen from inside
	Detail string `json:"detail,omitempty"`
	// SHA256 of data that was read, so the host can tell a real read.
	SHA256 string `json:"sha256,omitempty"`
}

// Answer is the probe's report.
type Answer struct {
	V     int             `json:"v"`
	Nonce string          `json:"nonce"`
	Run   string          `json:"run"`
	PIDs  []uint32        `json:"pids"` // lingering descendants
	Items map[string]Item `json:"items"`
}

const (
	maxAnswer = 256 << 10
	maxItems  = 64
	maxPIDs   = 16
	maxText   = 300
)

var itemID = regexp.MustCompile(`^[a-z0-9.]{1,32}$`)

// Clean makes text from a box safe to print: one line, printable ASCII or
// letters, limited length (no console control sequences).
func Clean(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r < 0x20 || r >= 0x7f && r < 0xa0 || r == 0x2028 || r == 0x2029 || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069 {
			r = ' '
		}
		out = append(out, r)
		if len(out) == maxText {
			break
		}
	}
	return string(out)
}

// ParseAnswer validates an answer against the plan it must belong to.
func ParseAnswer(b []byte, p Plan) (Answer, error) {
	var a Answer
	if len(b) > maxAnswer {
		return a, errors.New("answer too large")
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&a); err != nil {
		return a, fmt.Errorf("answer: %w", err)
	}
	if _, err := d.Token(); err != io.EOF {
		return a, errors.New("answer: trailing data")
	}
	if a.V != Version || a.Nonce != p.Nonce || a.Run != p.Run {
		return a, errors.New("answer does not belong to this run")
	}
	if len(a.Items) > maxItems || len(a.PIDs) > maxPIDs {
		return a, errors.New("answer: too many entries")
	}
	for k, it := range a.Items {
		if !itemID.MatchString(k) || len(it.SHA256) > 64 {
			return a, errors.New("answer: invalid entry")
		}
		it.Detail = Clean(it.Detail)
		a.Items[k] = it
	}
	return a, nil
}

// ReadLimited reads a regular file of at most maxAnswer bytes.
func ReadLimited(path string) ([]byte, error) {
	st, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, maxAnswer+1))
}
