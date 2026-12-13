// Package app orquestra a sessão interativa: detecção → splash → painel + monitor.
package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/conectae/crypt-agent/internal/brand"
	"github.com/conectae/crypt-agent/internal/crypt"
	"github.com/conectae/crypt-agent/internal/safe"
	"github.com/conectae/crypt-agent/internal/splash"
	"github.com/conectae/crypt-agent/internal/tui"
	"github.com/conectae/crypt-agent/internal/watch"
	"github.com/mattn/go-isatty"
	"golang.org/x/term"
)

// Invocation reúne o que decide se a splash aparece.
type Invocation struct {
	Command     string // "" (raiz), "chat", "encrypt", "decrypt"...
	NoAnimation bool
	StdoutTTY   bool
	StdinTTY    bool
	Env         func(string) string
}

// Reduced indica preferência de movimento reduzido (configurada via ambiente).
func Reduced(get func(string) string) bool {
	for _, k := range []string{"CRYPT_AGENT_REDUCED_MOTION", "REDUCE_MOTION", "PREFERS_REDUCED_MOTION"} {
		v := strings.ToLower(get(k))
		if v == "1" || v == "true" || v == "yes" {
			return true
		}
	}
	return false
}

// ShouldSplash aplica as regras de exibição: só em sessões interativas da raiz
// ou do `chat`, uma única vez por processo/árvore de processos.
func ShouldSplash(i Invocation) bool {
	if i.Command != "" && i.Command != "chat" {
		return false
	}
	if !i.StdoutTTY || !i.StdinTTY || i.NoAnimation {
		return false
	}
	get := i.Env
	if get == nil {
		get = func(string) string { return "" }
	}
	if get("CONECTAE_SPLASH_SHOWN") != "" || Reduced(get) || get("TERM") == "dumb" {
		return false
	}
	return true
}

// Options da sessão.
type Options struct {
	Command     string
	NoAnimation bool
	Graphics    string
	Version     string
}

// Interactive roda splash (quando cabível) e depois o painel com o monitor de pasta.
func Interactive(o Options) error {
	outTTY := isatty.IsTerminal(os.Stdout.Fd()) || isatty.IsCygwinTerminal(os.Stdout.Fd())
	inTTY := isatty.IsTerminal(os.Stdin.Fd()) || isatty.IsCygwinTerminal(os.Stdin.Fd())
	caps := brand.Detect(brand.OSEnv(outTTY, inTTY), o.Graphics)
	w, h, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		w, h = 80, 24
	}

	// Chave e pastas (antes da splash: falhas aparecem em texto simples).
	dirs := watch.DefaultDirs()
	if err := dirs.Ensure(); err != nil {
		return fmt.Errorf("não foi possível criar as pastas de trabalho: %w", err)
	}
	keyDir, err := crypt.KeyDir()
	if err != nil {
		return fmt.Errorf("pasta da chave: %w", err)
	}
	id, created, err := crypt.LoadOrCreateIdentity(keyDir)
	if err != nil {
		return fmt.Errorf("chave de criptografia: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	events := make(chan watch.Event, 64)
	session := &crypt.Session{}
	go watch.Run(ctx, watch.Config{Dirs: dirs, ID: id, Session: session}, events)

	// Sem terminal interativo: modo texto (útil em serviços/redirecionamento).
	if !outTTY || !inTTY {
		fmt.Printf("Monitorando %s\n", safe.Text(dirs.In))
		for {
			select {
			case <-ctx.Done():
				return nil
			case e := <-events:
				if e.Err != nil {
					fmt.Printf("ERRO %s: %s\n", safe.Text(e.Name), safe.Text(e.Err.Error()))
				} else {
					fmt.Printf("OK %s -> %s\n", safe.Text(e.Name), safe.Text(e.Out))
				}
			}
		}
	}

	inv := Invocation{Command: o.Command, NoAnimation: o.NoAnimation, StdoutTTY: outTTY, StdinTTY: inTTY, Env: os.Getenv}
	if ShouldSplash(inv) {
		res := splash.Run(splash.Options{Duration: 1500 * time.Millisecond, Width: w, Height: h, Caps: caps})
		_ = os.Setenv("CONECTAE_SPLASH_SHOWN", "1")
		if res.Cancelled {
			return nil
		}
		// Nível A: o PNG oficial é desenhado fora do Bubble Tea. Falha → segue sem imagem.
		if res.Completed && !res.Skipped && res.Err == nil && !res.TooSmall && caps.Level == brand.LevelGraphics {
			if err := brand.ShowLogoImage(caps.Protocol, w, h); err == nil {
				time.Sleep(450 * time.Millisecond)
				brand.ClearImages(caps.Protocol)
			}
			os.Stdout.WriteString("\x1b[2J\x1b[H")
		}
	}
	info := tui.Info{Dirs: dirs, KeyPath: crypt.KeyPath(keyDir), PublicKey: id.Recipient().String(), KeyCreated: created, Session: session}
	_, err = tea.NewProgram(tui.New(caps, o.Version, info, events, w, h), tea.WithAltScreen()).Run()
	return err
}
