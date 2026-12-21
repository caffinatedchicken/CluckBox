// Package sbie drives an official, unmodified Sandboxie installation.
// This file is the policy part: plain Go, testable anywhere.
package sbie

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/netip"
	"regexp"
	"strings"
)

// Setting is one line of a box section.
type Setting struct{ Key, Value string }

func (s Setting) String() string { return s.Key + "=" + s.Value }

// Policy is what CLUCKBOX asks Sandboxie to enforce.
type Policy struct {
	Box       string
	StoreDir  string   // where the box keeps its files
	Blocked   []string // folders the box may not even read
	Network   bool     // false: write no network rules (caller must say so)
	AllowPort string   // "127.0.0.1:PORT": the only permitted destination
}

// Settings that need a paid supporter certificate. Without one Sandboxie
// ends the program after five minutes, refuses to start it, or ignores the
// setting. CLUCKBOX must be fully useful without a certificate.
var CertificateOnly = []string{
	"UsePrivacyMode", "UseRuleSpecificity", "UseSecurityMode", "SysCallLockDown",
	"RestrictDevices", "ConfidentialBox", "ProtectHostImages", "NoSecurityIsolation",
	"UseFileImage", "UseRamDisk", "NetworkUseProxy", "NetworkDnsFilter",
}

// Holes are settings that open a path out of the box. Policies never
// produce them; the self-test uses two of them on purpose.
var Holes = []string{
	"OpenFilePath", "OpenPipePath", "OpenKeyPath", "OpenConfPath", "OpenIpcPath", "OpenWinClass", "OpenClsid",
	"BreakoutProcess", "BreakoutFolder", "BreakoutDocument",
	"OriginalToken", "UnfilteredToken", "UnrestrictedToken", "UnstrippedToken",
	"DisableFileFilter", "DisableKeyFilter", "DisableObjectFilter", "NoSecurityFiltering",
}

// allowedKeys is the complete list of what a policy may write.
var allowedKeys = map[string]bool{
	"Enabled": true, "FileRootPath": true, "SandboxieLogon": true, "BlockNetworkFiles": true,
	"ClosedFilePath": true, "ClosedIpcPath": true, "NetworkAccess": true,
}

var boxName = regexp.MustCompile(`^Cluck_[A-Za-z0-9_]{1,24}$`)

// checkPath accepts a plain absolute drive path. Everything that could start
// a new line, another setting, a program prefix ("a.exe,path"), a variable or
// a wildcard is refused.
func checkPath(p string) error {
	if len(p) < 4 || len(p) > 240 || p[1] != ':' || p[2] != '\\' ||
		!(p[0] >= 'A' && p[0] <= 'Z' || p[0] >= 'a' && p[0] <= 'z') {
		return fmt.Errorf("not a plain drive path: %q", p)
	}
	for _, r := range p[2:] {
		if r < 0x20 || r == 0x7f || r == 0x85 || r == 0x2028 || r == 0x2029 || strings.ContainsRune(`*?%,;="<>|!:/`, r) {
			return fmt.Errorf("character %q not allowed in path %q", r, p)
		}
	}
	for _, part := range strings.Split(p[3:], `\`) {
		if part == "" || part == "." || part == ".." || strings.HasSuffix(part, " ") || strings.HasSuffix(part, ".") {
			return fmt.Errorf("path is not normalised: %q", p)
		}
	}
	return nil
}

// Settings translates the policy. It fails rather than leaving anything out.
func (p Policy) Settings() ([]Setting, error) {
	if !boxName.MatchString(p.Box) {
		return nil, fmt.Errorf("invalid box name %q", p.Box)
	}
	if err := checkPath(p.StoreDir); err != nil {
		return nil, err
	}
	out := []Setting{
		{"Enabled", "y"},
		{"FileRootPath", p.StoreDir},
		{"SandboxieLogon", "y"},
		{"BlockNetworkFiles", "y"},
	}
	for _, b := range p.Blocked {
		if err := checkPath(b); err != nil {
			return nil, err
		}
		out = append(out, Setting{"ClosedFilePath", b})
	}
	switch {
	case p.Network:
		// Without a matching rule Sandboxie ALLOWS traffic, so the broad
		// block comes first and the one exception names address and port.
		out = append(out, Setting{"NetworkAccess", "*,Block"})
		if p.AllowPort != "" {
			ap, err := netip.ParseAddrPort(p.AllowPort)
			if err != nil || !ap.Addr().IsLoopback() || !ap.Addr().Is4() || ap.Port() == 0 {
				return nil, fmt.Errorf("allowed destination must be 127.x.x.x:port, not %q", p.AllowPort)
			}
			out = append(out, Setting{"NetworkAccess", fmt.Sprintf("*,Allow;Port=%d;Address=%s;Protocol=TCP", ap.Port(), ap.Addr())})
		}
		// Names must not leave through Windows' shared DNS service.
		out = append(out, Setting{"ClosedIpcPath", `\RPC Control\DNSResolver`})
	case p.AllowPort != "":
		return nil, fmt.Errorf("an allowed port needs network rules")
	}
	for _, s := range out {
		if !allowedKeys[s.Key] {
			return nil, fmt.Errorf("setting %s is not on the list of permitted settings", s.Key)
		}
	}
	return out, nil
}

// SelfTestSettings returns a deliberately open box: host files and one
// registry key are writable, nothing is blocked. Only for proving that the
// verifier notices.
func SelfTestSettings(box, store, openDir, regKey string) ([]Setting, error) {
	s, err := Policy{Box: box, StoreDir: store}.Settings()
	if err != nil {
		return nil, err
	}
	if err := checkPath(openDir); err != nil {
		return nil, err
	}
	return append(s,
		Setting{"OpenFilePath", openDir + `\`},
		Setting{"OpenKeyPath", `HKEY_CURRENT_USER\Software\` + regKey},
	), nil
}

// Hash identifies a set of settings.
func Hash(ss []Setting) string {
	h := sha256.New()
	for _, s := range ss {
		fmt.Fprintf(h, "%s\n", s)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// ParsePIDList reads the output of "Start.exe /listpids": a count, then one
// process ID per line. The count must match, otherwise the list is unusable.
func ParsePIDList(b []byte) ([]uint32, error) {
	f := strings.Fields(string(b))
	if len(f) == 0 {
		return nil, fmt.Errorf("empty process list")
	}
	nums := make([]uint32, len(f))
	for i, s := range f {
		if _, err := fmt.Sscanf(s, "%d", &nums[i]); err != nil || fmt.Sprint(nums[i]) != s {
			return nil, fmt.Errorf("unexpected process list entry %q", s)
		}
	}
	if int(nums[0]) != len(nums)-1 {
		return nil, fmt.Errorf("process list says %d but contains %d", nums[0], len(nums)-1)
	}
	return nums[1:], nil
}

// MinVersion is the oldest core version accepted: it contains the fixes for
// the sandbox escapes published in October 2026.
var MinVersion = [3]uint16{5, 73, 7}

// VersionOK compares a file version with MinVersion.
func VersionOK(v [3]uint16) bool {
	for i := range v {
		if v[i] != MinVersion[i] {
			return v[i] > MinVersion[i]
		}
	}
	return true
}
