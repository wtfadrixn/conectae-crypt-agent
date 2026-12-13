package brand

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func env(m map[string]string, out, in bool) Env {
	return Env{Get: func(k string) string { return m[k] }, StdoutTTY: out, StdinTTY: in}
}

func TestDetect(t *testing.T) {
	u := map[string]string{"LANG": "pt_BR.UTF-8"}
	with := func(extra map[string]string) map[string]string {
		m := map[string]string{}
		for k, v := range u {
			m[k] = v
		}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	cases := []struct {
		name  string
		e     Env
		force string
		lvl   Level
		proto Protocol
	}{
		{"pipe", env(with(map[string]string{"TERM": "xterm-kitty"}), false, true), "", LevelASCII, ""},
		{"kitty", env(with(map[string]string{"TERM": "xterm-kitty"}), true, true), "", LevelGraphics, ProtoKitty},
		{"iterm", env(with(map[string]string{"TERM": "xterm-256color", "TERM_PROGRAM": "iTerm.app"}), true, true), "", LevelGraphics, ProtoITerm2},
		{"sixel", env(with(map[string]string{"TERM": "foot"}), true, true), "", LevelGraphics, ProtoSixel},
		{"xterm genérico", env(with(map[string]string{"TERM": "xterm-256color"}), true, true), "", LevelUnicode, ""},
		{"tmux nega gráfico", env(with(map[string]string{"TERM": "tmux-256color", "TMUX": "/x", "KITTY_WINDOW_ID": "1"}), true, true), "", LevelUnicode, ""},
		{"NO_COLOR", env(with(map[string]string{"TERM": "xterm-kitty", "NO_COLOR": "1"}), true, true), "", LevelUnicode, ""},
		{"dumb", env(with(map[string]string{"TERM": "dumb"}), true, true), "", LevelASCII, ""},
		{"sem UTF-8", env(map[string]string{"TERM": "xterm", "LANG": "C"}, true, true), "", LevelASCII, ""},
		{"TERM vazio desconhecido", env(u, true, true), "", LevelASCII, ""},
		{"Windows Terminal", env(map[string]string{"WT_SESSION": "x"}, true, true), "", LevelUnicode, ""},
		{"force ascii", env(with(map[string]string{"TERM": "xterm-kitty"}), true, true), "ascii", LevelASCII, ""},
		{"force sixel", env(with(map[string]string{"TERM": "xterm-256color"}), true, true), "sixel", LevelGraphics, ProtoSixel},
		{"force env", env(with(map[string]string{"TERM": "xterm-256color", "CRYPT_AGENT_GRAPHICS": "unicode"}), true, true), "", LevelUnicode, ""},
	}
	for _, c := range cases {
		got := Detect(c.e, c.force)
		if got.Level != c.lvl || got.Protocol != c.proto {
			t.Errorf("%s: got %v/%q (%s), want %v/%q", c.name, got.Level, got.Protocol, got.Reason, c.lvl, c.proto)
		}
	}
	if Detect(env(map[string]string{"TERM": "xterm", "LANG": "x.UTF-8", "NO_COLOR": "1"}, true, true), "").Color {
		t.Error("NO_COLOR deve desligar cor")
	}
}

func TestClassFor(t *testing.T) {
	for _, c := range []struct {
		w, h int
		want Class
	}{{120, 40, ClassLarge}, {90, 28, ClassLarge}, {89, 40, ClassMedium}, {60, 20, ClassMedium}, {40, 10, ClassSmall}, {10, 3, ClassTiny}, {0, 0, ClassTiny}} {
		if got := ClassFor(c.w, c.h); got != c.want {
			t.Errorf("ClassFor(%d,%d)=%v want %v", c.w, c.h, got, c.want)
		}
	}
}

func TestLogoGrid(t *testing.T) {
	g, err := LogoGrid(84)
	if err != nil {
		t.Fatal(err)
	}
	var lime, white, accent int
	for _, p := range g.P {
		if !p.On {
			continue
		}
		if p.Lime {
			lime++
		} else {
			white++
		}
		if p.Accent {
			accent++
			if !p.Lime {
				t.Fatal("acento deve ser verde-lima")
			}
		}
	}
	if lime == 0 || white == 0 || accent == 0 {
		t.Fatalf("lime=%d white=%d accent=%d", lime, white, accent)
	}
	// proporção preservada (2013x480)
	if want := 84 * 480 / 2013; g.H < want || g.H > want+3 {
		t.Errorf("altura %d fora da proporção (~%d)", g.H, want)
	}
}

func TestRenderGridWidthAndMono(t *testing.T) {
	for _, cols := range []int{56, 84} {
		g, _ := LogoGrid(cols)
		for _, mono := range []bool{true, false} {
			lines := RenderGrid(g, mono)
			if len(lines) != g.H/2 {
				t.Fatalf("linhas=%d", len(lines))
			}
			for _, l := range lines {
				if w := lipgloss.Width(l); w != cols {
					t.Fatalf("largura %d != %d", w, cols)
				}
				if mono && strings.Contains(l, "\x1b") {
					t.Fatal("mono não pode conter escapes")
				}
			}
		}
	}
	if s := strings.Join(RenderGrid(mustGrid(t, 84), true), ""); !strings.Contains(s, "▒") || !strings.Contains(s, "█") {
		t.Error("mono deve diferenciar lime (▒) de branco (█)")
	}
}

func mustGrid(t *testing.T, c int) *Grid {
	g, err := LogoGrid(c)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestInvalidImages(t *testing.T) {
	if _, err := DecodeLogo(nil); err == nil {
		t.Error("vazio deve falhar")
	}
	if _, err := DecodeLogo([]byte("não sou png")); err == nil {
		t.Error("lixo deve falhar")
	}
	if _, err := Rasterize(nil, 40); err == nil {
		t.Error("nil deve falhar")
	}
	img, _ := Logo()
	if _, err := Rasterize(img, 2); err == nil {
		t.Error("largura mínima")
	}
}

func TestASCIISignatureIsPlain(t *testing.T) {
	for _, l := range ASCIISignature() {
		for _, r := range l {
			if r > 126 || r < 32 {
				t.Fatalf("caractere não ASCII/controle: %q", r)
			}
		}
	}
}

func TestFitCells(t *testing.T) {
	c, r := FitCells(2013, 480, 8, 16, 90, 40)
	if c != 90 {
		t.Errorf("cols=%d", c)
	}
	ratio := float64(c*8) / float64(r*16)
	if ratio < 2013.0/480*0.9 || ratio > 2013.0/480*1.15 {
		t.Errorf("proporção distorcida: %v", ratio)
	}
	c, r = FitCells(2013, 480, 8, 16, 200, 6) // limitado por altura
	if r != 6 || c*8*480 > 6*16*2013+8*480 {
		t.Errorf("limite de altura: %d×%d", c, r)
	}
	if c, r := FitCells(2013, 480, 8, 16, 0, 5); c != 0 || r != 0 {
		t.Error("sem espaço deve devolver 0")
	}
}

func TestShowLogoImageInvalidProtocol(t *testing.T) {
	if err := ShowLogoImage("xyz", 100, 40); err == nil {
		t.Error("protocolo inválido deve falhar sem panic")
	}
}
