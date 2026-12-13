package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/conectae/crypt-agent/internal/brand"
	"github.com/conectae/crypt-agent/internal/crypt"
	"github.com/conectae/crypt-agent/internal/watch"
)

func info() Info {
	return Info{Dirs: watch.Dirs{In: `C:\Users\valnei\conectae-crypt-agent\crypt-agent\colocar-aqui`, Dec: `C:\Users\valnei\conectae-crypt-agent\crypt-agent\descriptografar`, Out: `C:\Users\valnei\conectae-crypt-agent\crypt-agent\resultado`, Done: `C:\x\processados`},
		KeyPath: `C:\Users\valnei\AppData\Roaming\ConectaeCrypt\chave.txt`, KeyCreated: true}
}

func TestViewFitsWindow(t *testing.T) {
	caps := []brand.Caps{{Level: brand.LevelUnicode, Color: true}, {Level: brand.LevelUnicode}, {Level: brand.LevelASCII}}
	for _, c := range caps {
		for _, sz := range [][2]int{{120, 40}, {95, 30}, {60, 20}, {40, 10}, {25, 8}, {10, 3}} {
			m := New(c, "t", info(), nil, sz[0], sz[1])
			for i := 0; i < 12; i++ {
				mm, _ := m.Update(evMsg(watch.Event{Time: time.Now(), Name: "arquivo-com-nome-bem-longo.pdf", Op: "criptografado", Out: "arquivo-com-nome-bem-longo.pdf.age"}))
				m = mm.(Model)
			}
			v := m.View()
			if lipgloss.Width(v) > sz[0] || lipgloss.Height(v) > sz[1] {
				t.Errorf("%v %v: %dx%d excede a janela", c.Level, sz, lipgloss.Width(v), lipgloss.Height(v))
			}
		}
	}
}

func TestEventsAndKeys(t *testing.T) {
	ch := make(chan watch.Event, 1)
	m := New(brand.Caps{Level: brand.LevelUnicode, Color: true}, "t", info(), ch, 120, 40)
	if m.Init() == nil {
		t.Fatal("Init deve aguardar eventos")
	}
	mm, cmd := m.Update(evMsg(watch.Event{Name: "a", Err: errors.New("x")}))
	if len(mm.(Model).log) != 1 || cmd == nil {
		t.Error("evento deve ser registrado e continuar aguardando")
	}
	mm, _ = mm.Update(tea.WindowSizeMsg{Width: 50, Height: 12})
	if mm.(Model).w != 50 {
		t.Error("resize ignorado")
	}
	if _, cmd := mm.Update(tea.KeyMsg{Type: tea.KeyCtrlC}); cmd == nil {
		t.Error("ctrl+c deve sair")
	}
}

func typeKeys(m Model, keys ...tea.KeyMsg) Model {
	for _, k := range keys {
		mm, _ := m.Update(k)
		m = mm.(Model)
	}
	return m
}

func runes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func TestPasswordPromptFlow(t *testing.T) {
	sess := &crypt.Session{}
	in := info()
	in.Session = sess
	m := New(brand.Caps{Level: brand.LevelUnicode, Color: true}, "t", in, nil, 120, 40)
	enter := tea.KeyMsg{Type: tea.KeyEnter}

	// 'q' dentro do prompt é texto, não sair
	m = typeKeys(m, runes("s"), runes("q"), runes("uadrado-9"))
	if m.mode != pwFirst || string(m.buf) != "quadrado-9" {
		t.Fatalf("mode=%v buf=%q", m.mode, string(m.buf))
	}
	if strings.Contains(m.View(), "quadrado") {
		t.Error("a senha não pode aparecer na tela")
	}
	m = typeKeys(m, enter, runes("quadrado-9"), enter)
	if pw, _ := sess.Get(); pw != "quadrado-9" || m.mode != pwNone {
		t.Fatalf("senha não aplicada: %q", pw)
	}
	if !strings.Contains(m.View(), "ATIVA") {
		t.Error("status deve indicar senha ativa")
	}
	m = typeKeys(m, runes("x"))
	if pw, _ := sess.Get(); pw != "" {
		t.Error("x deve remover a senha")
	}
	// confirmação diferente não altera nada
	m = typeKeys(m, runes("s"), runes("primeira-123"), enter, runes("segunda-1234"), enter)
	if pw, _ := sess.Get(); pw != "" {
		t.Error("senhas diferentes não podem ser aplicadas")
	}
	// curta é recusada; esc cancela
	m = typeKeys(m, runes("s"), runes("123"), enter)
	if m.mode != pwNone || m.pwNote == "" {
		t.Error("senha curta deve ser recusada com aviso")
	}
	m = typeKeys(m, runes("s"), tea.KeyMsg{Type: tea.KeyEsc})
	if m.mode != pwNone {
		t.Error("esc cancela")
	}
}

func TestHostileFileNamesCannotInjectTerminalCodes(t *testing.T) {
	m := New(brand.Caps{Level: brand.LevelUnicode, Color: true}, "t", info(), nil, 120, 40)
	hostile := "a\x1b[2J\x1b]0;pwn\x07\nOK falso -> b\u202Efdp.exe"
	for _, e := range []watch.Event{
		{Time: time.Now(), Name: hostile, Op: "criptografado", Out: hostile + ".age"},
		{Time: time.Now(), Name: hostile, Err: errors.New("falha " + hostile)},
	} {
		mm, _ := m.Update(evMsg(e))
		m = mm.(Model)
	}
	v := m.View()
	for _, bad := range []string{"\x1b[2J", "\x1b]0;", "\x07", "\u202e"} {
		if strings.Contains(v, bad) {
			t.Errorf("sequência perigosa %q chegou à tela", bad)
		}
	}
}
