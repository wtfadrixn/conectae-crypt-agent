// Package watch monitora pastas: em "colocar-aqui" arquivos comuns são criptografados e
// os .age descriptografados; em "descriptografar" tudo é descriptografado.
package watch

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"filippo.io/age"
	"github.com/conectae/crypt-agent/internal/crypt"
)

// Dirs são as pastas de trabalho. Dec ("descriptografar") é opcional.
type Dirs struct{ In, Dec, Out, Done string }

// DefaultDirs: ao lado do programa (a pasta-pai se o exe estiver em "bin").
// CRYPT_AGENT_HOME sobrescreve.
func DefaultDirs() Dirs {
	base := os.Getenv("CRYPT_AGENT_HOME")
	if base == "" {
		if exe, err := os.Executable(); err == nil {
			base = filepath.Dir(exe)
			if strings.EqualFold(filepath.Base(base), "bin") {
				base = filepath.Dir(base)
			}
		} else {
			base, _ = os.Getwd()
		}
	}
	return Dirs{In: filepath.Join(base, "colocar-aqui"), Dec: filepath.Join(base, "descriptografar"), Out: filepath.Join(base, "resultado"), Done: filepath.Join(base, "processados")}
}

// Ensure cria as pastas.
func (d Dirs) Ensure() error {
	for _, p := range []string{d.In, d.Dec, d.Out, d.Done} {
		if p == "" {
			continue
		}
		if err := os.MkdirAll(p, 0o700); err != nil {
			return err
		}
	}
	return nil
}

// Event descreve o resultado do processamento de um arquivo.
type Event struct {
	Time time.Time
	Name string
	Op   string // "criptografado" | "descriptografado"
	Out  string // nome do arquivo gerado
	Err  error
}

// Config da varredura.
type Config struct {
	Dirs     Dirs
	ID       *age.X25519Identity
	Session  *crypt.Session // senha ativa (opcional)
	Interval time.Duration  // padrão 500ms
}

type sig struct {
	size int64
	mod  time.Time
}
type entry struct {
	s      sig
	stable int
}

func ignored(name string) bool {
	l := strings.ToLower(name)
	if strings.HasPrefix(l, ".") || strings.HasPrefix(l, "~$") || l == "desktop.ini" || l == "thumbs.db" {
		return true
	}
	for _, s := range []string{".part", ".tmp", ".crdownload", ".partial", ".download"} {
		if strings.HasSuffix(l, s) {
			return true
		}
	}
	return false
}

// Run varre a pasta de entrada até ctx ser cancelado. Um arquivo só é processado
// depois de ficar estável (tamanho/data iguais) por duas varreduras seguidas,
// para não pegar cópias em andamento.
func Run(ctx context.Context, cfg Config, ev chan<- Event) {
	if cfg.Interval <= 0 {
		cfg.Interval = 500 * time.Millisecond
	}
	crypt.CleanupStale(cfg.Dirs.Out)
	seen := map[string]*entry{}
	type fail struct {
		s   sig
		ver int
	}
	failed := map[string]fail{}
	send := func(e Event) {
		e.Time = time.Now()
		select {
		case ev <- e:
		case <-ctx.Done():
		}
	}
	scanDir := func(dir string, decryptOnly bool, present map[string]bool) {
		ents, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range ents {
			name := e.Name()
			if e.IsDir() || ignored(name) {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			key := filepath.Join(dir, name)
			present[key] = true
			s := sig{info.Size(), info.ModTime()}
			pw, ver := cfg.Session.Get()
			if f, ok := failed[key]; ok {
				if f.s == s && f.ver == ver {
					continue // mesma falha: só tenta de novo se o arquivo ou a senha mudarem
				}
				delete(failed, key)
			}
			en := seen[key]
			if en == nil || en.s != s {
				seen[key] = &entry{s: s}
				continue
			}
			en.stable++
			if en.stable < 2 {
				continue
			}
			path := key
			opt := crypt.Options{ID: cfg.ID, Password: pw}
			var dst, op string
			if decryptOnly {
				dst, err = crypt.Decrypt(path, opt, cfg.Dirs.Out)
				op = "descriptografado"
			} else {
				dst, op, err = crypt.Auto(path, opt, cfg.Dirs.Out)
			}
			if err == nil {
				if mv := crypt.UniquePath(cfg.Dirs.Done, name); os.Rename(path, mv) != nil {
					failed[key] = fail{s, ver} // não reprocessar em loop
				}
				delete(seen, key)
				send(Event{Name: name, Op: op, Out: filepath.Base(dst)})
				continue
			}
			failed[key] = fail{s, ver}
			send(Event{Name: name, Err: err})
		}
	}
	scan := func() {
		present := map[string]bool{}
		scanDir(cfg.Dirs.In, false, present)
		if cfg.Dirs.Dec != "" {
			scanDir(cfg.Dirs.Dec, true, present)
		}
		for n := range seen {
			if !present[n] {
				delete(seen, n)
			}
		}
	}
	t := time.NewTicker(cfg.Interval)
	defer t.Stop()
	scan()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			scan()
		}
	}
}
