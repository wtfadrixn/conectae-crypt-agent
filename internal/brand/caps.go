package brand

import (
	"os"
	"strings"
)

// Level é o nível de renderização escolhido.
type Level int

const (
	LevelASCII    Level = iota // Nível C
	LevelUnicode               // Nível B
	LevelGraphics              // Nível A
)

func (l Level) String() string {
	switch l {
	case LevelGraphics:
		return "graphics"
	case LevelUnicode:
		return "unicode"
	default:
		return "ascii"
	}
}

// Protocol identifica o protocolo gráfico (Nível A).
type Protocol string

const (
	ProtoNone   Protocol = ""
	ProtoKitty  Protocol = "kitty"
	ProtoITerm2 Protocol = "iterm2"
	ProtoSixel  Protocol = "sixel"
)

// Caps descreve o que o terminal suporta.
type Caps struct {
	Level    Level
	Protocol Protocol
	Color    bool   // false com NO_COLOR ou TERM=dumb
	Reason   string // explicação curta da decisão (útil em debug/testes)
}

// Env abstrai o ambiente para tornar a detecção testável.
type Env struct {
	Get       func(string) string
	StdoutTTY bool
	StdinTTY  bool
}

// OSEnv usa as variáveis de ambiente reais.
func OSEnv(stdoutTTY, stdinTTY bool) Env {
	return Env{Get: os.Getenv, StdoutTTY: stdoutTTY, StdinTTY: stdinTTY}
}

func hasUTF8(vals ...string) bool {
	for _, v := range vals {
		u := strings.ToUpper(v)
		if strings.Contains(u, "UTF-8") || strings.Contains(u, "UTF8") {
			return true
		}
	}
	return false
}

// Detect decide o nível de renderização. É conservadora: só escolhe protocolo
// gráfico com evidência explícita (variáveis de terminal ou override do usuário);
// nunca presume pelo sistema operacional e nunca consulta o terminal via stdin
// (isso conflitaria com o Bubble Tea).
//
// force aceita: "", "auto", "ascii", "unicode", "kitty", "iterm2", "sixel".
func Detect(e Env, force string) Caps {
	get := func(k string) string {
		if e.Get == nil {
			return ""
		}
		return e.Get(k)
	}
	term := strings.ToLower(get("TERM"))
	color := get("NO_COLOR") == "" && term != "dumb"

	if !e.StdoutTTY {
		return Caps{Level: LevelASCII, Color: false, Reason: "stdout não é um terminal"}
	}
	force = strings.ToLower(strings.TrimSpace(force))
	if force == "" || force == "auto" {
		force = strings.ToLower(strings.TrimSpace(get("CRYPT_AGENT_GRAPHICS")))
	}
	if force == "ascii" {
		return Caps{Level: LevelASCII, Color: color, Reason: "forçado: ascii"}
	}
	if term == "dumb" {
		return Caps{Level: LevelASCII, Color: false, Reason: "TERM=dumb"}
	}
	known := get("WT_SESSION") != "" || get("TERM_PROGRAM") != "" || get("ConEmuANSI") == "ON"
	if term == "" && !known {
		return Caps{Level: LevelASCII, Color: color, Reason: "TERM ausente e terminal desconhecido"}
	}
	utf8 := hasUTF8(get("LC_ALL"), get("LC_CTYPE"), get("LANG")) || get("WT_SESSION") != "" || get("TERM_PROGRAM") != ""
	if !utf8 {
		return Caps{Level: LevelASCII, Color: color, Reason: "locale sem UTF-8"}
	}
	uni := Caps{Level: LevelUnicode, Color: color, Reason: "UTF-8 sem protocolo gráfico confirmado"}
	if force == "unicode" {
		uni.Reason = "forçado: unicode"
		return uni
	}
	if !color {
		uni.Reason = "NO_COLOR: imagem colorida desativada"
		return uni
	}
	switch force {
	case "kitty", "iterm2", "sixel":
		return Caps{Level: LevelGraphics, Protocol: Protocol(force), Color: true, Reason: "forçado: " + force}
	}
	if get("TMUX") != "" || get("STY") != "" || strings.HasPrefix(term, "screen") || strings.HasPrefix(term, "tmux") {
		uni.Reason = "multiplexador (tmux/screen): passthrough gráfico não confiável"
		return uni
	}
	prog := strings.ToLower(get("TERM_PROGRAM"))
	switch {
	case term == "xterm-kitty" || get("KITTY_WINDOW_ID") != "" || prog == "ghostty" || term == "xterm-ghostty":
		return Caps{Level: LevelGraphics, Protocol: ProtoKitty, Color: true, Reason: "Kitty graphics (variáveis do terminal)"}
	case prog == "iterm.app" || prog == "wezterm" || get("LC_TERMINAL") == "iTerm2":
		return Caps{Level: LevelGraphics, Protocol: ProtoITerm2, Color: true, Reason: "iTerm2 graphics (variáveis do terminal)"}
	case strings.Contains(term, "sixel") || strings.HasPrefix(term, "foot") || term == "mlterm":
		return Caps{Level: LevelGraphics, Protocol: ProtoSixel, Color: true, Reason: "Sixel (TERM)"}
	}
	return uni
}
