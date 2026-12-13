package splash

import (
	"errors"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/conectae/crypt-agent/internal/brand"
)

var t0 = time.Unix(1000, 0)

func newM(w, h int) Model {
	m := New(Options{Width: w, Height: h, Duration: time.Second, Caps: brand.Caps{Level: brand.LevelUnicode, Color: true}})
	mm, _ := m.Update(capsMsg(m.opt.Caps))
	return mm.(Model)
}

func step(m Model, ms int) Model {
	mm, _ := m.Update(tickMsg(t0.Add(time.Duration(ms) * time.Millisecond)))
	return mm.(Model)
}

func TestPhasesProgress(t *testing.T) {
	m := newM(120, 40)
	want := map[int]Phase{0: Detecting, 150: Particles, 400: Forming, 800: Revealing}
	for _, ms := range []int{0, 150, 400, 800} {
		m = step(m, ms)
		if m.Phase() != want[ms] {
			t.Errorf("t=%dms fase=%v want %v", ms, m.Phase(), want[ms])
		}
		if m.View() == "" {
			t.Errorf("t=%dms view vazia", ms)
		}
	}
	m = step(m, 1000)
	if m.Phase() != Ready || !m.Done() || !m.Result().Completed || m.Result().Skipped {
		t.Errorf("fim: %+v", m.Result())
	}
}

func TestWaitsForCaps(t *testing.T) {
	m := New(Options{Width: 120, Height: 40, Duration: time.Second})
	mm, _ := m.Update(tickMsg(t0))
	mm, _ = mm.Update(tickMsg(t0.Add(400 * time.Millisecond)))
	if mm.(Model).Phase() != Detecting {
		t.Error("não deve avançar antes de conhecer o terminal")
	}
}

func TestSkipAndCancel(t *testing.T) {
	for _, k := range []tea.KeyMsg{{Type: tea.KeyEnter}, {Type: tea.KeySpace, Runes: []rune{' '}}} {
		mm, cmd := newM(120, 40).Update(k)
		r := mm.(Model).Result()
		if !r.Skipped || !r.Completed || cmd == nil {
			t.Errorf("skip %v: %+v", k, r)
		}
	}
	mm, _ := newM(120, 40).Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if !mm.(Model).Result().Cancelled {
		t.Error("ctrl+c deve cancelar")
	}
}

func TestSmallTerminalSkipsAnimation(t *testing.T) {
	m := New(Options{Width: 30, Height: 10, Duration: time.Second})
	mm, _ := m.Update(capsMsg(brand.Caps{}))
	r := mm.(Model).Result()
	if !r.TooSmall || !r.Completed {
		t.Errorf("%+v", r)
	}
}

func TestResizeRebuildsAndNeverOverflows(t *testing.T) {
	m := step(newM(120, 40), 400)
	for _, sz := range [][2]int{{100, 30}, {60, 20}, {95, 28}} {
		mm, _ := m.Update(tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
		m = mm.(Model)
		if m.Done() {
			t.Fatalf("%v não deveria encerrar", sz)
		}
		if m.grid.W > sz[0] {
			t.Errorf("grade %d > largura %d", m.grid.W, sz[0])
		}
	}
	mm, _ := m.Update(tea.WindowSizeMsg{Width: 20, Height: 5})
	if !mm.(Model).Result().TooSmall {
		t.Error("terminal minúsculo deve encerrar sem animar")
	}
}

func TestRenderFailureDoesNotBlock(t *testing.T) {
	m := New(Options{Width: 120, Height: 40, LoadGrid: func(int) (*brand.Grid, error) { return nil, errors.New("boom") }})
	mm, cmd := m.Update(capsMsg(brand.Caps{}))
	r := mm.(Model).Result()
	if r.Err == nil || r.Completed || cmd == nil {
		t.Errorf("%+v", r)
	}
}

func TestParticlesDeriveFromLogo(t *testing.T) {
	g, _ := brand.LogoGrid(84)
	ps := NewParticles(g, 1)
	if len(ps) != g.Count() {
		t.Fatalf("partículas=%d pixels=%d", len(ps), g.Count())
	}
	final := Form(ps, g.W, g.H, 1)
	for _, p := range ps {
		if !final.At(p.TX, p.TY).On {
			t.Fatal("em t=1 todo alvo deve estar aceso")
		}
	}
	if Form(NewParticles(g, 1), g.W, g.H, 0.3).Count() == 0 {
		t.Error("forming deve desenhar algo")
	}
	if a, b := NewParticles(g, 7), NewParticles(g, 7); a[10].SX != b[10].SX {
		t.Error("seed deve ser determinística")
	}
	r := Reveal(g, 0.5)
	if r.Count() != g.Count() {
		t.Error("reveal não pode mudar a silhueta")
	}
}
