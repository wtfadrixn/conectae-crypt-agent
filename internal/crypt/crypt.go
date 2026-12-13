// Package crypt criptografa/descriptografa arquivos com age (chave X25519 gerada
// automaticamente na primeira execução).
package crypt

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"filippo.io/age"
	"github.com/conectae/crypt-agent/internal/safe"
)

// Ext é a extensão dos arquivos criptografados.
const Ext = ".age"

const keyFile = "chave.txt"

// KeyDir devolve a pasta da chave (CRYPT_AGENT_KEY_DIR ou %APPDATA%\ConectaeCrypt).
func KeyDir() (string, error) {
	if d := os.Getenv("CRYPT_AGENT_KEY_DIR"); d != "" {
		return d, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "ConectaeCrypt"), nil
}

// KeyPath devolve o caminho do arquivo de chave dentro de dir.
func KeyPath(dir string) string { return filepath.Join(dir, keyFile) }

// LoadOrCreateIdentity lê a chave existente ou cria uma nova (created=true).
func LoadOrCreateIdentity(dir string) (id *age.X25519Identity, created bool, err error) {
	path := KeyPath(dir)
	b, rerr := os.ReadFile(path)
	if rerr == nil {
		ids, perr := age.ParseIdentities(bytes.NewReader(b))
		if perr != nil || len(ids) == 0 {
			return nil, false, fmt.Errorf("arquivo de chave inválido: %s", path)
		}
		x, ok := ids[0].(*age.X25519Identity)
		if !ok {
			return nil, false, fmt.Errorf("tipo de chave não suportado em %s", path)
		}
		if safe.TooOpen(path) { // chave legível por outros usuários: restringe ao dono
			_ = safe.Protect(path, false)
		}
		return x, false, nil
	}
	if !errors.Is(rerr, fs.ErrNotExist) {
		return nil, false, rerr
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, false, err
	}
	_ = safe.Protect(dir, true)
	x, err := age.GenerateX25519Identity()
	if err != nil {
		return nil, false, err
	}
	content := fmt.Sprintf("# criado em: %s\n# chave publica: %s\n%s\n", time.Now().Format(time.RFC3339), x.Recipient(), x)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, false, err
	}
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		return nil, false, err
	}
	if err := f.Close(); err != nil {
		return nil, false, err
	}
	_ = safe.Protect(path, false)
	return x, true, nil
}

// UniquePath devolve dir/name ou, se já existir, "nome (2).ext", "nome (3).ext"...
func UniquePath(dir, name string) string {
	p := filepath.Join(dir, name)
	if _, err := os.Lstat(p); errors.Is(err, fs.ErrNotExist) {
		return p
	}
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 2; ; i++ {
		p = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", stem, i, ext))
		if _, err := os.Lstat(p); errors.Is(err, fs.ErrNotExist) {
			return p
		}
	}
}

// writeAtomic escreve em arquivo temporário e só então renomeia: nunca deixa saída parcial.
func writeAtomic(dst string, fill func(io.Writer) error) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".conectae-*.part")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(name)
		}
	}()
	if err = fill(tmp); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, dst)
}

// openRegular abre só arquivos comuns: links simbólicos, junções, dispositivos e
// pastas são recusados (não seguimos atalhos para fora da pasta). Confere também que
// o arquivo aberto é o mesmo que foi verificado (evita troca entre a checagem e o uso).
func openRegular(src string) (*os.File, error) {
	name := filepath.Base(src)
	lst, err := os.Lstat(src)
	if err != nil {
		return nil, err
	}
	if !lst.Mode().IsRegular() {
		return nil, fmt.Errorf("%s não é um arquivo comum (pastas e atalhos/links não são processados)", name)
	}
	f, err := os.Open(src)
	if err != nil {
		return nil, err
	}
	st, err := f.Stat()
	if err != nil || !os.SameFile(lst, st) {
		f.Close()
		return nil, fmt.Errorf("%s mudou durante a leitura; tente novamente", name)
	}
	return f, nil
}

// CleanupStale remove restos de saídas parciais (.conectae-*.part) deixados por uma
// queda de energia ou encerramento forçado. Retorna quantos foram removidos.
func CleanupStale(dir string) int {
	matches, _ := filepath.Glob(filepath.Join(dir, ".conectae-*.part"))
	n := 0
	for _, m := range matches {
		if st, err := os.Lstat(m); err == nil && st.Mode().IsRegular() && os.Remove(m) == nil {
			n++
		}
	}
	return n
}

// EncryptFile gera outDir/<nome>.age. Não altera o original.
func EncryptFile(src string, rcpt age.Recipient, outDir string) (string, error) {
	in, err := openRegular(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	dst := UniquePath(outDir, filepath.Base(src)+Ext)
	err = writeAtomic(dst, func(w io.Writer) error {
		ew, err := age.Encrypt(w, rcpt)
		if err != nil {
			return err
		}
		if _, err := io.Copy(ew, in); err != nil {
			return err
		}
		return ew.Close()
	})
	if err != nil {
		return "", err
	}
	return dst, nil
}

// ErrWrongKey indica que o arquivo não foi feito para esta chave (ou não é age).
var ErrWrongKey = errors.New("não foi possível abrir: chave diferente da usada para criptografar, ou arquivo inválido/corrompido")

// DecryptFile gera outDir/<nome sem .age>. Não altera o original.
func DecryptFile(src string, id age.Identity, outDir string) (string, error) {
	in, err := openRegular(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	base := filepath.Base(src)
	name := base
	if strings.EqualFold(filepath.Ext(base), Ext) {
		name = base[:len(base)-len(Ext)]
	}
	if name == "" || name == base {
		name = base + ".descriptografado"
	}
	dst := UniquePath(outDir, name)
	err = writeAtomic(dst, func(w io.Writer) error {
		r, err := age.Decrypt(in, id)
		if err != nil {
			return ErrWrongKey
		}
		if _, err := io.Copy(w, r); err != nil {
			return ErrWrongKey
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return dst, nil
}

// MaxWorkFactor limita o custo do scrypt aceito ao abrir arquivos (padrão do age ao criar: 18).
const MaxWorkFactor = 19

// MinPasswordLen é o tamanho mínimo aceito para senhas.
const MinPasswordLen = 8

var (
	// ErrNeedsPassword: o arquivo foi protegido por senha e nenhuma foi informada.
	ErrNeedsPassword = errors.New("este arquivo exige senha (no painel, tecle s)")
	// ErrWrongPassword: senha não confere ou arquivo corrompido.
	ErrWrongPassword = errors.New("senha incorreta ou arquivo corrompido")
)

// ValidatePassword aplica a regra mínima de senha.
func ValidatePassword(p string) error {
	if len([]rune(p)) < MinPasswordLen {
		return fmt.Errorf("a senha precisa ter pelo menos %d caracteres", MinPasswordLen)
	}
	return nil
}

// Session guarda a senha ativa só na memória (nunca em disco). A senha anterior é
// zerada ao ser substituída (melhor esforço; Go não garante apagar cópias de strings).
type Session struct {
	mu  sync.RWMutex
	pw  []byte
	ver int
}

// Set define (ou limpa, com "") a senha e incrementa a versão.
func (s *Session) Set(p string) {
	s.mu.Lock()
	safe.Wipe(s.pw)
	s.pw = []byte(p)
	s.ver++
	s.mu.Unlock()
}

// Get devolve a senha e a versão atual. Seguro com s == nil.
func (s *Session) Get() (string, int) {
	if s == nil {
		return "", 0
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return string(s.pw), s.ver
}

// Options define como processar: chave (padrão) ou senha (age/scrypt).
type Options struct {
	ID       *age.X25519Identity
	Password string
}

// IsPasswordProtected informa se um .age foi criptografado com senha (stanza scrypt).
func IsPasswordProtected(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	buf := make([]byte, 512)
	n, _ := io.ReadFull(f, buf)
	const magic = "age-encryption.org/v1\n"
	b := buf[:n]
	if !bytes.HasPrefix(b, []byte(magic)) {
		return false, nil
	}
	return bytes.HasPrefix(b[len(magic):], []byte("-> scrypt ")), nil
}

// Encrypt criptografa src. Com Password, usa só senha (sem depender da chave).
func Encrypt(src string, opt Options, outDir string) (string, error) {
	var rcpt age.Recipient = opt.ID.Recipient()
	if opt.Password != "" {
		if err := ValidatePassword(opt.Password); err != nil {
			return "", err
		}
		r, err := age.NewScryptRecipient(opt.Password)
		if err != nil {
			return "", err
		}
		rcpt = r
	}
	return EncryptFile(src, rcpt, outDir)
}

// Decrypt descriptografa src. Arquivos protegidos por senha exigem Password
// (ErrNeedsPassword); arquivos de chave abrem com ID mesmo que haja senha ativa.
func Decrypt(src string, opt Options, outDir string) (string, error) {
	byPass, err := IsPasswordProtected(src)
	if err != nil {
		return "", err
	}
	if !byPass {
		return DecryptFile(src, opt.ID, outDir)
	}
	if opt.Password == "" {
		return "", ErrNeedsPassword
	}
	sid, err := age.NewScryptIdentity(opt.Password)
	if err != nil {
		return "", err
	}
	sid.SetMaxWorkFactor(MaxWorkFactor) // um .age malicioso não pode exigir memória/tempo absurdos
	dst, err := DecryptFile(src, sid, outDir)
	if errors.Is(err, ErrWrongKey) {
		err = ErrWrongPassword
	}
	return dst, err
}

// Auto criptografa arquivos comuns e descriptografa os terminados em .age.
func Auto(src string, opt Options, outDir string) (dst, op string, err error) {
	if strings.EqualFold(filepath.Ext(src), Ext) {
		dst, err = Decrypt(src, opt, outDir)
		return dst, "descriptografado", err
	}
	dst, err = Encrypt(src, opt, outDir)
	return dst, "criptografado", err
}
