package brand

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Cores da identidade (derivadas da logo oficial) — sem azul, roxo ou rosa.
const (
	ColorWhite = "#F5F5F5"
	ColorLime  = "#C8F901"
	ColorGray  = "#8A8A8A"
	ColorDim   = "#5A5A5A"
)

// RenderGrid converte a grade em linhas de meio-blocos Unicode (Nível B).
// mono=true (NO_COLOR) diferencia verde-lima de branco por glifo (▒ vs █).
func RenderGrid(g *Grid, mono bool) []string {
	if g == nil {
		return nil
	}
	lines := make([]string, 0, g.H/2)
	for r := 0; r < g.H/2; r++ {
		var sb strings.Builder
		var run strings.Builder
		var curFg, curBg string
		flush := func() {
			if run.Len() == 0 {
				return
			}
			if mono || (curFg == "" && curBg == "") {
				sb.WriteString(run.String())
			} else {
				st := lipgloss.NewStyle()
				if curFg != "" {
					st = st.Foreground(lipgloss.Color(curFg))
				}
				if curBg != "" {
					st = st.Background(lipgloss.Color(curBg))
				}
				sb.WriteString(st.Render(run.String()))
			}
			run.Reset()
		}
		for x := 0; x < g.W; x++ {
			t, b := g.At(x, 2*r), g.At(x, 2*r+1)
			var ch, fg, bg string
			switch {
			case !t.On && !b.On:
				ch = " "
			case mono:
				if (t.On && t.Lime) || (b.On && b.Lime) {
					ch = "▒"
				} else {
					switch {
					case t.On && b.On:
						ch = "█"
					case t.On:
						ch = "▀"
					default:
						ch = "▄"
					}
				}
			case t.On && b.On:
				ch, fg, bg = "▀", hex(t), hex(b)
			case t.On:
				ch, fg = "▀", hex(t)
			default:
				ch, fg = "▄", hex(b)
			}
			if fg != curFg || bg != curBg {
				flush()
				curFg, curBg = fg, bg
			}
			run.WriteString(ch)
		}
		flush()
		lines = append(lines, sb.String())
	}
	return lines
}

func hex(p Pixel) string { return fmt.Sprintf("#%02X%02X%02X", p.R, p.G, p.B) }

// ASCIISignature é o Nível C: assinatura compacta, só ASCII, sem controle.
func ASCIISignature() []string {
	return []string{
		"+--------------------------+",
		"|  Conectae  Crypt Agent   |",
		"+--------------------------+",
	}
}

// CompactMark é a marca simplificada para janelas pequenas (UTF-8).
func CompactMark(color bool) string {
	if !color {
		return "Conectaê"
	}
	w := lipgloss.NewStyle().Foreground(lipgloss.Color(ColorWhite)).Bold(true)
	l := lipgloss.NewStyle().Foreground(lipgloss.Color(ColorLime)).Bold(true)
	return w.Render("Conecta") + l.Render("ê")
}
