// Package splash implementa a abertura animada (Bubble Tea) da marca Conectaê.
package splash

import (
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/conectae/crypt-agent/internal/brand"
)

// Phase é o estado da máquina de estados.
type Phase int

const (
	Detecting Phase = iota
	Particles
	Forming
	Revealing
	Ready
)

func (p Phase) String() string {
	return [...]string{"detecting", "particles", "forming", "revealing", "ready"}[p]
}

// Fração da duração total em que cada fase termina.
var phaseEnd = [...]float64{0.07, 0.27, 0.67, 0.93, 1}

const frameInterval = time.Second / 30

type tickMsg time.Time
type capsMsg brand.Caps

// Options configura a splash.
type Options struct {
	Duration time.Duration
	Width    int
	Height   int
	Detect   func() brand.Caps                   // padrão: caps fixas de Caps
	Caps     brand.Caps                          // usado se Detect == nil
	LoadGrid func(cols int) (*brand.Grid, error) // padrão: brand.LogoGrid
}

// Result resume como a splash terminou.
type Result struct {
	Completed bool // chegou a Ready
	Skipped   bool // Enter/Espaço
	Cancelled bool // Ctrl+C
	TooSmall  bool
	Err       error // falha de renderização (o agente segue sem splash)
	Caps      brand.Caps
}

// Model é o modelo Bubble Tea da splash.
type Model struct {
	opt     Options
	w, h    int
	phase   Phase
	caps    brand.Caps
	known   bool
	start   time.Time
	elapsed time.Duration
	grid    *brand.Grid
	parts   []Particle
	cols    int
	res     Result
	done    bool
}

// New cria o modelo.
func New(o Options) Model {
	if o.Duration <= 0 {
		o.Duration = 1500 * time.Millisecond
	}
	if o.LoadGrid == nil {
		o.LoadGrid = brand.LogoGrid
	}
	m := Model{opt: o, w: o.Width, h: o.Height}
	return m
}

// Phase devolve a fase atual.
func (m Model) Phase() Phase { return m.phase }

// Result devolve o resultado (válido após o término).
func (m Model) Result() Result { r := m.res; r.Caps = m.caps; return r }

// Done indica se a splash terminou.
func (m Model) Done() bool { return m.done }

func (m Model) detectCmd() tea.Cmd {
	return func() tea.Msg {
		if m.opt.Detect != nil {
			return capsMsg(m.opt.Detect())
		}
		return capsMsg(m.opt.Caps)
	}
}

func tick() tea.Cmd {
	return tea.Tick(frameInterval, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// Init inicia detecção e temporizador do framework (sem loops bloqueantes).
func (m Model) Init() tea.Cmd { return tea.Batch(m.detectCmd(), tick()) }

func (m *Model) finish(r Result) tea.Cmd {
	m.res.Completed = r.Completed
	m.res.Skipped = r.Skipped
	m.res.Cancelled = r.Cancelled
	m.res.TooSmall = r.TooSmall
	m.res.Err = r.Err
	m.done = true
	return tea.Quit
}

// ensure prepara grade/partículas para a largura atual.
func (m *Model) ensure() tea.Cmd {
	class := brand.ClassFor(m.w, m.h)
	cols := brand.LogoCols(class, m.w)
	if cols == 0 {
		return m.finish(Result{Completed: true, TooSmall: true})
	}
	if cols == m.cols && m.grid != nil {
		return nil
	}
	g, err := m.opt.LoadGrid(cols)
	if err != nil {
		return m.finish(Result{Err: err})
	}
	m.cols, m.grid, m.parts = cols, g, NewParticles(g, 42)
	return nil
}

// Update trata mensagens.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.done {
		return m, nil
	}
	switch msg := msg.(type) {
	case capsMsg:
		m.caps, m.known = brand.Caps(msg), true
		return m, m.ensure()
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		return m, m.ensure()
	case tea.KeyMsg:
		switch msg.String() {
		case "enter", " ", "space":
			m.phase = Ready
			return m, m.finish(Result{Completed: true, Skipped: true})
		case "ctrl+c":
			return m, m.finish(Result{Cancelled: true})
		}
	case tickMsg:
		t := time.Time(msg)
		if m.start.IsZero() {
			m.start = t
		}
		m.elapsed = t.Sub(m.start)
		frac := float64(m.elapsed) / float64(m.opt.Duration)
		ph := Ready
		for i, e := range phaseEnd {
			if frac < e {
				ph = Phase(i)
				break
			}
		}
		if ph > Detecting && !m.known { // só avança após conhecer o terminal
			ph = Detecting
		}
		if m.grid == nil && ph > Detecting { // sem grade (tamanho ainda desconhecido)
			if cmd := m.ensure(); cmd != nil {
				return m, cmd
			}
		}
		m.phase = ph
		if ph == Ready {
			return m, m.finish(Result{Completed: true})
		}
		return m, tick()
	}
	return m, nil
}

func progress(frac, from, to float64) float64 { return clamp01((frac - from) / (to - from)) }

// frame monta a grade da fase atual.
func (m Model) frame() *brand.Grid {
	if m.grid == nil {
		return nil
	}
	frac := float64(m.elapsed) / float64(m.opt.Duration)
	switch m.phase {
	case Particles:
		return Scatter(m.parts, m.grid.W, m.grid.H, progress(frac, phaseEnd[0], phaseEnd[1]))
	case Forming:
		return Form(m.parts, m.grid.W, m.grid.H, progress(frac, phaseEnd[1], phaseEnd[2]))
	case Revealing, Ready:
		return Reveal(m.grid, progress(frac, phaseEnd[2], phaseEnd[3]))
	}
	return nil
}

// View desenha o quadro atual centralizado.
func (m Model) View() string {
	if m.done || m.w == 0 || m.h == 0 {
		return ""
	}
	var lines []string
	if g := m.frame(); g != nil {
		lines = brand.RenderGrid(g, !m.caps.Color)
	} else {
		lines = []string{lipgloss.NewStyle().Foreground(lipgloss.Color(brand.ColorDim)).Render("· · ·")}
	}
	body := strings.Join(lines, "\n")
	if m.h > len(lines)+3 {
		hint := "Enter ou Espaço para pular"
		if m.caps.Color {
			hint = lipgloss.NewStyle().Foreground(lipgloss.Color(brand.ColorDim)).Render(hint)
		}
		body += "\n\n" + hint
	}
	return lipgloss.Place(m.w, m.h, lipgloss.Center, lipgloss.Center, body)
}

// Run executa a splash em tela alternativa e devolve o resultado. Nunca devolve
// erro fatal: falhas gráficas são registradas em Result.Err.
func Run(o Options) (res Result) {
	defer func() {
		if r := recover(); r != nil {
			res = Result{Err: errPanic{r}}
		}
	}()
	m := New(o)
	final, err := tea.NewProgram(m, tea.WithAltScreen(), tea.WithOutput(os.Stdout)).Run()
	if err != nil {
		return Result{Err: err}
	}
	return final.(Model).Result()
}

type errPanic struct{ v any }

func (e errPanic) Error() string { return "splash: pânico recuperado" }
