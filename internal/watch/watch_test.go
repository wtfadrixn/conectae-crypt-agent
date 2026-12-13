package watch

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"filippo.io/age"
	"github.com/conectae/crypt-agent/internal/crypt"
)

func setup(t *testing.T) (Config, chan Event, context.CancelFunc) {
	id, _ := age.GenerateX25519Identity()
	base := t.TempDir()
	d := Dirs{In: filepath.Join(base, "in"), Out: filepath.Join(base, "out"), Done: filepath.Join(base, "done")}
	if err := d.Ensure(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	ev := make(chan Event, 16)
	cfg := Config{Dirs: d, ID: id, Interval: 20 * time.Millisecond}
	go Run(ctx, cfg, ev)
	return cfg, ev, cancel
}

func next(t *testing.T, ev chan Event) Event {
	t.Helper()
	select {
	case e := <-ev:
		return e
	case <-time.After(3 * time.Second):
		t.Fatal("timeout aguardando evento")
		return Event{}
	}
}

func TestDropEncryptsThenDecrypts(t *testing.T) {
	cfg, ev, cancel := setup(t)
	defer cancel()
	data := []byte("documento importante")
	os.WriteFile(filepath.Join(cfg.Dirs.In, "doc.txt"), data, 0o644)
	e := next(t, ev)
	if e.Err != nil || e.Op != "criptografado" || e.Out != "doc.txt.age" {
		t.Fatalf("%+v", e)
	}
	if _, err := os.Stat(filepath.Join(cfg.Dirs.In, "doc.txt")); err == nil {
		t.Error("original deve sair da pasta de entrada")
	}
	if _, err := os.Stat(filepath.Join(cfg.Dirs.Done, "doc.txt")); err != nil {
		t.Error("original deve ir para processados (nada é apagado)")
	}
	enc, _ := os.ReadFile(filepath.Join(cfg.Dirs.Out, "doc.txt.age"))
	os.WriteFile(filepath.Join(cfg.Dirs.In, "doc.txt.age"), enc, 0o644)
	e = next(t, ev)
	if e.Err != nil || e.Op != "descriptografado" || e.Out != "doc.txt (2)" && e.Out != "doc.txt" {
		t.Fatalf("%+v", e)
	}
	got, _ := os.ReadFile(filepath.Join(cfg.Dirs.Out, e.Out))
	if !bytes.Equal(got, data) {
		t.Error("conteúdo difere")
	}
}

func TestWaitsForStableFile(t *testing.T) {
	cfg, ev, cancel := setup(t)
	defer cancel()
	p := filepath.Join(cfg.Dirs.In, "copia.bin")
	f, _ := os.Create(p)
	for i := 0; i < 8; i++ { // arquivo "crescendo" por ~160ms
		f.Write([]byte("0123456789"))
		f.Sync()
		time.Sleep(20 * time.Millisecond)
		select {
		case e := <-ev:
			t.Fatalf("processou arquivo ainda em cópia: %+v", e)
		default:
		}
	}
	f.Close()
	if e := next(t, ev); e.Err != nil || e.Op != "criptografado" {
		t.Fatalf("%+v", e)
	}
}

func TestFailureReportedOnceAndIgnoredFiles(t *testing.T) {
	cfg, ev, cancel := setup(t)
	defer cancel()
	os.WriteFile(filepath.Join(cfg.Dirs.In, "download.crdownload"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(cfg.Dirs.In, "falso.age"), []byte("não sou age"), 0o644)
	e := next(t, ev)
	if e.Err == nil || e.Name != "falso.age" {
		t.Fatalf("%+v", e)
	}
	select {
	case e := <-ev:
		t.Fatalf("evento repetido/indevido: %+v", e)
	case <-time.After(250 * time.Millisecond):
	}
	if _, err := os.Stat(filepath.Join(cfg.Dirs.In, "falso.age")); err != nil {
		t.Error("arquivo com falha deve permanecer na entrada")
	}
	if ents, _ := os.ReadDir(cfg.Dirs.Out); len(ents) != 0 {
		t.Errorf("saída inesperada: %v", ents)
	}
}

func TestDefaultDirsHonorsEnv(t *testing.T) {
	t.Setenv("CRYPT_AGENT_HOME", "/x")
	if d := DefaultDirs(); filepath.Base(d.In) != "colocar-aqui" || filepath.Dir(d.In) != "/x" {
		t.Errorf("%+v", d)
	}
}

func TestPasswordRetryAfterSessionChange(t *testing.T) {
	sess := &crypt.Session{}
	id, _ := age.GenerateX25519Identity()
	base := t.TempDir()
	d := Dirs{In: filepath.Join(base, "in"), Out: filepath.Join(base, "out"), Done: filepath.Join(base, "done")}
	d.Ensure()
	// prepara um .age protegido por senha
	src := filepath.Join(base, "s.txt")
	os.WriteFile(src, []byte("segredo"), 0o644)
	enc, _, err := crypt.Auto(src, crypt.Options{ID: id, Password: "minha-senha-123"}, base)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ev := make(chan Event, 16)
	go Run(ctx, Config{Dirs: d, ID: id, Session: sess, Interval: 20 * time.Millisecond}, ev)
	b, _ := os.ReadFile(enc)
	os.WriteFile(filepath.Join(d.In, "s.txt.age"), b, 0o644)

	e := next(t, ev)
	if !errors.Is(e.Err, crypt.ErrNeedsPassword) {
		t.Fatalf("esperava pedir senha: %+v", e)
	}
	select {
	case e := <-ev:
		t.Fatalf("não deve repetir o erro: %+v", e)
	case <-time.After(200 * time.Millisecond):
	}
	sess.Set("minha-senha-123") // usuário informa a senha → nova tentativa automática
	e = next(t, ev)
	if e.Err != nil || e.Op != "descriptografado" {
		t.Fatalf("%+v", e)
	}
}

func TestDecryptFolderForcesDecrypt(t *testing.T) {
	id, _ := age.GenerateX25519Identity()
	base := t.TempDir()
	d := Dirs{In: filepath.Join(base, "in"), Dec: filepath.Join(base, "dec"), Out: filepath.Join(base, "out"), Done: filepath.Join(base, "done")}
	if err := d.Ensure(); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(base, "carta.txt")
	os.WriteFile(src, []byte("conteúdo secreto"), 0o644)
	enc, _, err := crypt.Auto(src, crypt.Options{ID: id}, base)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ev := make(chan Event, 16)
	go Run(ctx, Config{Dirs: d, ID: id, Interval: 20 * time.Millisecond}, ev)

	b, _ := os.ReadFile(enc)
	os.WriteFile(filepath.Join(d.Dec, "carta.txt.age"), b, 0o644)
	e := next(t, ev)
	if e.Err != nil || e.Op != "descriptografado" || e.Out != "carta.txt" {
		t.Fatalf("%+v", e)
	}
	if got, _ := os.ReadFile(filepath.Join(d.Out, "carta.txt")); string(got) != "conteúdo secreto" {
		t.Errorf("conteúdo: %q", got)
	}
	if _, err := os.Stat(filepath.Join(d.Dec, "carta.txt.age")); err == nil {
		t.Error("o .age deve sair da pasta de entrada")
	}
	// arquivo comum na pasta de descriptografar: erro claro, nada é criptografado por engano
	os.WriteFile(filepath.Join(d.Dec, "comum.txt"), []byte("não sou age"), 0o644)
	e = next(t, ev)
	if e.Err == nil || e.Op == "criptografado" {
		t.Fatalf("deveria falhar sem criptografar: %+v", e)
	}
	if ents, _ := os.ReadDir(d.Out); len(ents) != 1 {
		t.Errorf("saída inesperada: %v", ents)
	}
}
