// Package tui contém o painel principal: pastas monitoradas e log ao vivo.
package tui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/conectae/crypt-agent/internal/brand"
	"github.com/conectae/crypt-agent/internal/crypt"
	"github.com/conectae/crypt-agent/internal/safe"
	"github.com/conectae/crypt-agent/internal/watch"
)

// Info é o que o painel exibe sobre a sessão.
type Info struct {
	Dirs       watch.Dirs
	KeyPath    string
	PublicKey  string
	KeyCreated bool
	Session    *crypt.Session // senha ativa da sessão (só em memória)
}

type pwMode int

const (
	pwNone pwMode = iota
	pwFirst
	pwSecond
)

type evMsg watch.Event

// Model é o painel.
type Model struct {
	Caps    brand.Caps
	Version string
	Info    Info
	Events  <-chan watch.Event
	w, h    int
	log     []watch.Event
	mode    pwMode
	buf     []rune
	first   string
	pwNote  string
}

// New cria o painel.
func New(c brand.Caps, version string, info Info, ev <-chan watch.Event, w, h int) Model {
	return Model{Caps: c, Version: version, Info: info, Events: ev, w: w, h: h}
}

func waitEvent(ch <-chan watch.Event) tea.Cmd {
	if ch == nil {
		return nil
	}
	return func() tea.Msg { return evMsg(<-ch) }
}

func (m Model) Init() tea.Cmd { return waitEvent(m.Events) }

func openFolder(p string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), p)
	case "darwin":
		c = exec.Command("open", p)
	default:
		c = exec.Command("xdg-open", p)
	}
	_ = c.Start()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case evMsg:
		m.log = append(m.log, watch.Event(msg))
		if len(m.log) > 100 {
			m.log = m.log[len(m.log)-100:]
		}
		return m, waitEvent(m.Events)
	case tea.KeyMsg:
		if m.mode != pwNone {
			return m.updatePassword(msg)
		}
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit
		case "a":
			openFolder(m.Info.Dirs.In)
		case "d":
			openFolder(m.Info.Dirs.Dec)
		case "r":
			openFolder(m.Info.Dirs.Out)
		case "s":
			m.mode, m.buf, m.first, m.pwNote = pwFirst, nil, "", ""
		case "x":
			if m.Info.Session != nil {
				m.Info.Session.Set("")
				m.pwNote = "Senha removida: novos arquivos usam a chave."
			}
		}
	}
	return m, nil
}

// updatePassword trata a digitação (mascarada) da senha em duas etapas.
func (m Model) updatePassword(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return m, tea.Quit
	case tea.KeyEsc:
		safe.WipeRunes(m.buf)
		m.mode, m.buf, m.first = pwNone, nil, ""
		m.pwNote = "Cancelado."
	case tea.KeyBackspace:
		if len(m.buf) > 0 {
			m.buf = m.buf[:len(m.buf)-1]
		}
	case tea.KeySpace:
		m.buf = append(m.buf, ' ')
	case tea.KeyRunes:
		m.buf = append(m.buf, msg.Runes...)
	case tea.KeyEnter:
		pw := string(m.buf)
		safe.WipeRunes(m.buf)
		m.buf = nil
		if m.mode == pwFirst {
			if err := crypt.ValidatePassword(pw); err != nil {
				m.pwNote = err.Error()
				m.mode = pwNone
				return m, nil
			}
			m.first, m.mode = pw, pwSecond
			return m, nil
		}
		m.mode = pwNone
		if pw != m.first {
			m.pwNote = "As senhas não conferem. Tecle s para tentar de novo."
		} else if m.Info.Session != nil {
			m.Info.Session.Set(pw)
			m.pwNote = "Senha ativa nesta sessão."
		}
		m.first = ""
	}
	return m, nil
}

func (m Model) passwordStatus() string {
	if m.Info.Session != nil {
		if pw, _ := m.Info.Session.Get(); pw != "" {
			return m.styled("Senha: ATIVA", brand.ColorLime) + m.styled(" (novos arquivos usam só a senha; x remove)", brand.ColorGray)
		}
	}
	return m.styled("Senha: não definida (usa a chave) — tecle s para definir", brand.ColorGray)
}

func (m Model) passwordPrompt() string {
	label := "Digite a senha: "
	if m.mode == pwSecond {
		label = "Repita a senha:  "
	}
	dot := "•"
	if m.Caps.Level == brand.LevelASCII {
		dot = "*"
	}
	return m.styled(label, brand.ColorLime) + strings.Repeat(dot, len(m.buf)) + m.styled("   (Enter confirma · Esc cancela)", brand.ColorDim)
}

func (m Model) styled(s, color string) string {
	if !m.Caps.Color {
		return s
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(s)
}

// Header devolve a marca adequada ao tamanho.
func (m Model) Header() []string {
	if m.Caps.Level == brand.LevelASCII {
		return brand.ASCIISignature()
	}
	class := brand.ClassFor(m.w, m.h)
	if cols := brand.LogoCols(class, m.w); cols > 0 {
		if g, err := brand.LogoGrid(cols); err == nil {
			return brand.RenderGrid(g, !m.Caps.Color)
		}
	}
	return []string{brand.CompactMark(m.Caps.Color)}
}

func (m Model) logLine(e watch.Event) string {
	ts := e.Time.Format("15:04:05")
	ascii := m.Caps.Level == brand.LevelASCII
	if e.Err != nil {
		mark := "✖"
		if ascii {
			mark = "ERRO"
		}
		return m.styled(fmt.Sprintf("%s  %s %s: %s", ts, mark, safe.Text(e.Name), safe.Text(e.Err.Error())), brand.ColorGray)
	}
	mark, arrow := "✔", "→"
	if ascii {
		mark, arrow = "OK", "->"
	}
	op := strings.ToUpper(e.Op)
	return fmt.Sprintf("%s  %s %s  %s %s %s", ts, m.styled(mark, brand.ColorLime), m.styled(op, brand.ColorLime), safe.Text(e.Name), arrow, safe.Text(e.Out))
}

func (m Model) View() string {
	if m.w == 0 || m.h == 0 {
		return ""
	}
	class := brand.ClassFor(m.w, m.h)
	lines := append([]string{}, m.Header()...)
	if class != brand.ClassTiny {
		lines = append(lines, "")
		lines = append(lines, m.styled("CRIPTOGRAFAR — coloque o arquivo aqui:", brand.ColorGray))
		lines = append(lines, "  "+m.styled(safe.Text(m.Info.Dirs.In), brand.ColorLime))
		if m.Info.Dirs.Dec != "" {
			lines = append(lines, m.styled("DESCRIPTOGRAFAR — coloque o .age aqui:", brand.ColorGray))
			lines = append(lines, "  "+m.styled(safe.Text(m.Info.Dirs.Dec), brand.ColorLime))
		}
		if class >= brand.ClassMedium {
			lines = append(lines,
				m.styled("Resultado:  ", brand.ColorGray)+safe.Text(m.Info.Dirs.Out),
				m.styled("Originais:  ", brand.ColorGray)+safe.Text(m.Info.Dirs.Done),
				m.styled("Chave:      ", brand.ColorGray)+safe.Text(m.Info.KeyPath)+m.styled("  (faça backup!)", brand.ColorGray))
			if m.Info.KeyCreated {
				lines = append(lines, m.styled("Chave nova criada. Sem ela, os .age não podem ser abertos.", brand.ColorLime))
			}
		}
		if class >= brand.ClassMedium {
			lines = append(lines, m.passwordStatus())
		}
		if m.mode != pwNone {
			lines = append(lines, m.passwordPrompt())
		} else if m.pwNote != "" {
			lines = append(lines, m.styled(m.pwNote, brand.ColorGray))
		}
		lines = append(lines, "")
		room := m.h - len(lines) - 4
		if room > 8 {
			room = 8
		}
		if room > 0 {
			shown := m.log
			if len(shown) > room {
				shown = shown[len(shown)-room:]
			}
			if len(shown) == 0 {
				lines = append(lines, m.styled("Aguardando arquivos…", brand.ColorDim))
			}
			for _, e := range shown {
				lines = append(lines, m.logLine(e))
			}
		}
		if class >= brand.ClassMedium {
			lines = append(lines, "", m.styled("a criptografar · d descriptografar · r resultado · s senha · q sair", brand.ColorDim))
		}
	}
	out := strings.Join(lines, "\n")
	out = lipgloss.NewStyle().MaxWidth(m.w).MaxHeight(m.h).Render(out)
	return lipgloss.Place(m.w, m.h, lipgloss.Center, lipgloss.Center, out)
}
