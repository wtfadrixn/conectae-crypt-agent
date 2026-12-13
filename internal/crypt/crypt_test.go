package crypt

import (
	"bytes"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"filippo.io/age"
)

func TestKeyCreatedOnceAndReused(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "k")
	a, created, err := LoadOrCreateIdentity(dir)
	if err != nil || !created {
		t.Fatalf("created=%v err=%v", created, err)
	}
	b, created, err := LoadOrCreateIdentity(dir)
	if err != nil || created || a.String() != b.String() {
		t.Fatalf("chave deve ser reutilizada (created=%v err=%v)", created, err)
	}
	os.WriteFile(KeyPath(dir), []byte("lixo"), 0o600)
	if _, _, err := LoadOrCreateIdentity(dir); err == nil {
		t.Error("chave inválida deve dar erro, nunca sobrescrever")
	}
}

func roundtrip(t *testing.T, data []byte, name string) {
	t.Helper()
	id, _ := age.GenerateX25519Identity()
	src, out := t.TempDir(), t.TempDir()
	p := filepath.Join(src, name)
	os.WriteFile(p, data, 0o644)
	enc, op, err := Auto(p, Options{ID: id}, out)
	if err != nil || op != "criptografado" || filepath.Base(enc) != name+".age" {
		t.Fatalf("enc=%s op=%s err=%v", enc, op, err)
	}
	if b, _ := os.ReadFile(enc); len(data) > 0 && bytes.Contains(b, data[:min(len(data), 32)]) && len(data) > 32 {
		t.Error("conteúdo em claro no arquivo criptografado")
	}
	out2 := t.TempDir()
	dec, op, err := Auto(enc, Options{ID: id}, out2)
	if err != nil || op != "descriptografado" || filepath.Base(dec) != name {
		t.Fatalf("dec=%s op=%s err=%v", dec, op, err)
	}
	if got, _ := os.ReadFile(dec); !bytes.Equal(got, data) {
		t.Error("conteúdo difere após o ciclo")
	}
	if got, _ := os.ReadFile(p); !bytes.Equal(got, data) {
		t.Error("original foi alterado")
	}
}

func TestRoundtrip(t *testing.T) {
	big := make([]byte, 5<<20+123)
	rand.Read(big)
	roundtrip(t, []byte("olá, Conectaê"), "nota.txt")
	roundtrip(t, nil, "vazio.bin")
	roundtrip(t, big, "grande.pdf")
	roundtrip(t, []byte("x"), "sem extensão")
}

func TestWrongKeyAndCorruptLeaveNoOutput(t *testing.T) {
	a, _ := age.GenerateX25519Identity()
	b, _ := age.GenerateX25519Identity()
	src, out := t.TempDir(), t.TempDir()
	p := filepath.Join(src, "a.txt")
	os.WriteFile(p, bytes.Repeat([]byte("segredo "), 1000), 0o644)
	enc, _ := EncryptFile(p, a.Recipient(), src)
	dec := t.TempDir()
	if _, err := DecryptFile(enc, b, dec); !errors.Is(err, ErrWrongKey) {
		t.Errorf("chave errada: %v", err)
	}
	raw, _ := os.ReadFile(enc)
	raw[len(raw)-5] ^= 0xFF
	bad := filepath.Join(src, "b.txt.age")
	os.WriteFile(bad, raw, 0o644)
	if _, err := DecryptFile(bad, a, dec); err == nil {
		t.Error("corrompido deve falhar")
	}
	plain := filepath.Join(src, "c.age")
	os.WriteFile(plain, []byte("não sou age"), 0o644)
	if _, err := DecryptFile(plain, a, dec); err == nil {
		t.Error("não-age deve falhar")
	}
	for _, d := range []string{dec, out} {
		if e, _ := os.ReadDir(d); len(e) != 0 {
			t.Errorf("sobrou saída parcial em %s: %v", d, e)
		}
	}
	if _, err := EncryptFile(src, a.Recipient(), out); err == nil {
		t.Error("diretório não pode ser criptografado")
	}
	if _, err := EncryptFile(filepath.Join(src, "nao-existe"), a.Recipient(), out); err == nil {
		t.Error("arquivo inexistente")
	}
}

func TestUniquePathNeverOverwrites(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "a.txt.age"), []byte("1"), 0o644)
	os.WriteFile(filepath.Join(d, "a.txt (2).age"), []byte("2"), 0o644)
	if got := filepath.Base(UniquePath(d, "a.txt.age")); got != "a.txt (3).age" {
		t.Errorf("got %s", got)
	}
}

func TestDecryptNameWithoutAgeExt(t *testing.T) {
	id, _ := age.GenerateX25519Identity()
	d := t.TempDir()
	p := filepath.Join(d, "x.txt")
	os.WriteFile(p, []byte("a"), 0o644)
	enc, _ := EncryptFile(p, id.Recipient(), d)
	renamed := filepath.Join(d, "pacote.dat")
	os.Rename(enc, renamed)
	out, err := DecryptFile(renamed, id, d)
	if err != nil || filepath.Base(out) != "pacote.dat.descriptografado" {
		t.Errorf("%s %v", out, err)
	}
}

func TestPasswordMode(t *testing.T) {
	idA, _ := age.GenerateX25519Identity()
	idB, _ := age.GenerateX25519Identity() // "outro computador": chave diferente
	src, out := t.TempDir(), t.TempDir()
	p := filepath.Join(src, "folha.xlsx")
	data := []byte("salários 2026")
	os.WriteFile(p, data, 0o644)

	if _, _, err := Auto(p, Options{ID: idA, Password: "curta"}, out); err == nil {
		t.Error("senha curta deve ser recusada")
	}
	enc, _, err := Auto(p, Options{ID: idA, Password: "senha-forte-123"}, out)
	if err != nil {
		t.Fatal(err)
	}
	if ok, _ := IsPasswordProtected(enc); !ok {
		t.Error("deveria detectar proteção por senha")
	}
	if _, _, err := Auto(enc, Options{ID: idA}, t.TempDir()); !errors.Is(err, ErrNeedsPassword) {
		t.Errorf("sem senha: %v", err)
	}
	if _, _, err := Auto(enc, Options{ID: idA, Password: "senha-errada-1"}, t.TempDir()); !errors.Is(err, ErrWrongPassword) {
		t.Errorf("senha errada: %v", err)
	}
	dst := t.TempDir()
	got, _, err := Auto(enc, Options{ID: idB, Password: "senha-forte-123"}, dst) // outra chave, mesma senha
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(got); !bytes.Equal(b, data) {
		t.Error("conteúdo difere")
	}
	if e, _ := os.ReadDir(dst); len(e) != 1 {
		t.Errorf("saída parcial: %v", e)
	}
}

func TestKeyFileStillOpensWhenPasswordIsActive(t *testing.T) {
	id, _ := age.GenerateX25519Identity()
	d := t.TempDir()
	p := filepath.Join(d, "a.txt")
	os.WriteFile(p, []byte("k"), 0o644)
	enc, _, _ := Auto(p, Options{ID: id}, d)
	if ok, _ := IsPasswordProtected(enc); ok {
		t.Fatal("modo chave não pode parecer senha")
	}
	if _, _, err := Auto(enc, Options{ID: id, Password: "qualquer-senha-1"}, t.TempDir()); err != nil {
		t.Errorf("arquivo de chave deve abrir mesmo com senha ativa: %v", err)
	}
	if ok, _ := IsPasswordProtected(p); ok {
		t.Error("texto comum não é protegido por senha")
	}
}

func TestSession(t *testing.T) {
	var nilS *Session
	if pw, v := nilS.Get(); pw != "" || v != 0 {
		t.Error("nil seguro")
	}
	s := &Session{}
	s.Set("abc")
	pw, v := s.Get()
	s.Set("")
	pw2, v2 := s.Get()
	if pw != "abc" || pw2 != "" || v2 <= v {
		t.Errorf("%q %d %q %d", pw, v, pw2, v2)
	}
}

func TestSymlinkAndIrregularFilesRefused(t *testing.T) {
	id, _ := age.GenerateX25519Identity()
	d := t.TempDir()
	secret := filepath.Join(d, "segredo.txt")
	os.WriteFile(secret, []byte("fora da pasta"), 0o644)
	link := filepath.Join(d, "atalho.txt")
	if err := os.Symlink(secret, link); err != nil {
		t.Skip("symlink indisponível: ", err)
	}
	out := t.TempDir()
	if _, err := EncryptFile(link, id.Recipient(), out); err == nil {
		t.Error("link simbólico deve ser recusado")
	}
	if e, _ := os.ReadDir(out); len(e) != 0 {
		t.Errorf("sem saída para link: %v", e)
	}
}

func TestKeyFilePermissionsTightened(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("ACL do Windows")
	}
	dir := filepath.Join(t.TempDir(), "k")
	LoadOrCreateIdentity(dir)
	if st, _ := os.Stat(KeyPath(dir)); st.Mode().Perm()&0o077 != 0 {
		t.Errorf("chave criada com permissão aberta: %v", st.Mode().Perm())
	}
	os.Chmod(KeyPath(dir), 0o644) // alguém afrouxou
	if _, _, err := LoadOrCreateIdentity(dir); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(KeyPath(dir)); st.Mode().Perm()&0o077 != 0 {
		t.Errorf("deveria reapertar: %v", st.Mode().Perm())
	}
}

func TestCleanupStale(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, ".conectae-123.part"), []byte("parcial em claro"), 0o600)
	os.WriteFile(filepath.Join(d, "meu.part"), []byte("do usuário"), 0o600)
	if n := CleanupStale(d); n != 1 {
		t.Errorf("removidos=%d", n)
	}
	if _, err := os.Stat(filepath.Join(d, "meu.part")); err != nil {
		t.Error("não pode apagar arquivos do usuário")
	}
}

func TestExcessiveScryptWorkFactorRefused(t *testing.T) {
	r, _ := age.NewScryptRecipient("senha-forte-123")
	r.SetWorkFactor(MaxWorkFactor + 1)
	id, _ := age.GenerateX25519Identity()
	d := t.TempDir()
	p := filepath.Join(d, "a.txt")
	os.WriteFile(p, []byte("x"), 0o644)
	enc, err := EncryptFile(p, r, d)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, _, err = Auto(enc, Options{ID: id, Password: "senha-forte-123"}, t.TempDir())
	if err == nil {
		t.Fatal("custo acima do limite deve ser recusado")
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Errorf("a recusa deve ser imediata (levou %v)", time.Since(start))
	}
}
