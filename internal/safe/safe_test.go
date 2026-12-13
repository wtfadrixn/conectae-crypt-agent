package safe

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestTextNeutralizesControlSequences(t *testing.T) {
	cases := map[string]string{
		"normal ação 😀.pdf":  "normal ação 😀.pdf",
		"\x1b[2J\x1b[Hfake":  "?[2J?[Hfake",
		"\x1b]0;título\x07x": "?]0;título?x",
		"a\nOK falso -> b":   "a OK falso -> b",
		"doc\u202Efdp.exe":   "doc?fdp.exe",
		"c1\u009bX":          "c1?X",
		"del\x7fx":           "del?x",
		"zero\u200bwidth":    "zero?width",
		"inválido\xff\xfe":   "inválido??",
		"tab\there\r":        "tab here ",
	}
	for in, want := range cases {
		got := Text(in)
		if got != want {
			t.Errorf("Text(%q)=%q want %q", in, got, want)
		}
		if strings.ContainsAny(got, "\x1b\x07\x7f\n\r\t") {
			t.Errorf("sobrou controle em %q", got)
		}
	}
}

func TestWipe(t *testing.T) {
	b := []byte("segredo")
	Wipe(b)
	r := []rune("segredo")
	WipeRunes(r)
	for _, c := range b {
		if c != 0 {
			t.Fatal("bytes não zerados")
		}
	}
	for _, c := range r {
		if c != 0 {
			t.Fatal("runes não zerados")
		}
	}
}

func TestProtectUnix(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("ACL do Windows não é verificada aqui")
	}
	d := t.TempDir()
	f := filepath.Join(d, "k")
	os.WriteFile(f, []byte("x"), 0o644)
	if !TooOpen(f) {
		t.Fatal("0644 deve ser considerado aberto")
	}
	if err := Protect(f, false); err != nil || TooOpen(f) {
		t.Fatalf("err=%v", err)
	}
	if err := Protect(d, true); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(d); st.Mode().Perm() != 0o700 {
		t.Errorf("pasta %v", st.Mode().Perm())
	}
}
