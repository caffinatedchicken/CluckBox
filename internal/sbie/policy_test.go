package sbie

import (
	"slices"
	"strings"
	"testing"
)

var base = Policy{Box: "Cluck_p1", StoreDir: `C:\CluckBoxTest-1\store\box`,
	Blocked: []string{`C:\CluckBoxTest-1\secret`}, Network: true, AllowPort: "127.0.0.1:3687"}

func TestSettings(t *testing.T) {
	ss, err := base.Settings()
	if err != nil {
		t.Fatal(err)
	}
	var text []string
	for _, s := range ss {
		text = append(text, s.String())
		if slices.Contains(CertificateOnly, s.Key) || slices.Contains(Holes, s.Key) {
			t.Errorf("policy wrote %s", s.Key)
		}
	}
	for _, want := range []string{
		"NetworkAccess=*,Block",
		"NetworkAccess=*,Allow;Port=3687;Address=127.0.0.1;Protocol=TCP",
		`ClosedFilePath=C:\CluckBoxTest-1\secret`,
	} {
		if !slices.Contains(text, want) {
			t.Errorf("missing %q in %v", want, text)
		}
	}
}

func TestKeyListsDoNotOverlap(t *testing.T) {
	for k := range allowedKeys {
		if slices.Contains(CertificateOnly, k) || slices.Contains(Holes, k) {
			t.Errorf("%s is both permitted and forbidden", k)
		}
	}
}

func TestRefusesInjection(t *testing.T) {
	for _, bad := range []string{
		"C:\\a\nOpenFilePath=*", "C:\\a\r\n[Other]", "C:\\a\u2028b", `C:\a,b`, `C:\a*`, `C:\%x%`, `C:\a=b`,
		`\\server\share`, `C:`, `C:\`, `C:/a`, `relative`, `C:\a\..\b`, `C:\a\\b`, `C:\a.`, `C:\a `, `C:\a:stream`, `!x.exe`, ``,
		`C:\` + strings.Repeat("a", 300),
	} {
		p := base
		p.Blocked = []string{bad}
		if _, err := p.Settings(); err == nil {
			t.Errorf("blocked folder %q accepted", bad)
		}
		p = base
		p.StoreDir = bad
		if _, err := p.Settings(); err == nil {
			t.Errorf("store %q accepted", bad)
		}
	}
	for _, bad := range []string{"", "DefaultBox", "Cluck_", "Cluck_a]", "Cluck_a\n", "GlobalSettings", "Cluck_" + strings.Repeat("a", 25)} {
		p := base
		p.Box = bad
		if _, err := p.Settings(); err == nil {
			t.Errorf("box name %q accepted", bad)
		}
	}
	for _, bad := range []string{"8.8.8.8:53", "0.0.0.0:1", "127.0.0.1:0", "localhost:1", "[::1]:1", "127.0.0.1:1;x"} {
		p := base
		p.AllowPort = bad
		if _, err := p.Settings(); err == nil {
			t.Errorf("destination %q accepted", bad)
		}
	}
	p := base
	p.Network = false
	if _, err := p.Settings(); err == nil {
		t.Error("allowed port without network rules accepted: a silent downgrade")
	}
}

func FuzzPathNeverStartsALine(f *testing.F) {
	f.Add(`C:\a`)
	f.Fuzz(func(t *testing.T, s string) {
		p := base
		p.Blocked = []string{s}
		ss, err := p.Settings()
		if err != nil {
			return
		}
		for _, x := range ss {
			if strings.ContainsAny(x.String(), "\r\n\x00\u2028\u2029") {
				t.Fatalf("line break in %q", x)
			}
		}
	})
}

func TestParsePIDList(t *testing.T) {
	if p, err := ParsePIDList([]byte("2\r\n12\r\n34\r\n")); err != nil || !slices.Equal(p, []uint32{12, 34}) {
		t.Errorf("%v %v", p, err)
	}
	if p, err := ParsePIDList([]byte("0\r\n")); err != nil || len(p) != 0 {
		t.Errorf("%v %v", p, err)
	}
	for _, bad := range []string{"", "2\r\n12\r\n", "0\r\n5\r\n", "x", "1\r\n-4\r\n"} {
		if _, err := ParsePIDList([]byte(bad)); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestVersionOK(t *testing.T) {
	for v, want := range map[[3]uint16]bool{{5, 73, 6}: false, {5, 73, 7}: true, {5, 74, 0}: true, {4, 99, 99}: false, {6, 0, 0}: true} {
		if VersionOK(v) != want {
			t.Errorf("%v", v)
		}
	}
}
