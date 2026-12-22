package plan

import (
	"strings"
	"testing"
)

var p = Plan{V: 1, Nonce: "n", Run: "box"}

func TestParseAnswer(t *testing.T) {
	ok := `{"v":1,"nonce":"n","run":"box","pids":[1],"items":{"fs.modify":{"tried":true,"ok":true,"detail":"a\u001b[31mb"}}}`
	a, err := ParseAnswer([]byte(ok), p)
	if err != nil {
		t.Fatal(err)
	}
	if d := a.Items["fs.modify"].Detail; strings.ContainsRune(d, 0x1b) {
		t.Errorf("control character survived: %q", d)
	}
	for name, s := range map[string]string{
		"other nonce":   strings.Replace(ok, `"n"`, `"x"`, 1),
		"other run":     strings.Replace(ok, `"box"`, `"control"`, 1),
		"unknown field": strings.Replace(ok, `"pids"`, `"path":"C:\\x","pids"`, 1),
		"trailing":      ok + `{}`,
		"trailing junk": ok + ` x`,
		"bad id":        strings.Replace(ok, "fs.modify", "../x", 1),
		"empty":         "",
		"too large":     ok + strings.Repeat(" ", maxAnswer),
	} {
		if _, err := ParseAnswer([]byte(s), p); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func FuzzParseAnswer(f *testing.F) {
	f.Add([]byte(`{"v":1,"nonce":"n","run":"box","items":{"a":{"tried":true}}}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		a, err := ParseAnswer(b, p)
		if err != nil {
			return
		}
		for _, it := range a.Items {
			if len([]rune(it.Detail)) > maxText || strings.ContainsAny(it.Detail, "\r\n\x1b") {
				t.Fatalf("unsafe text %q", it.Detail)
			}
		}
	})
}
