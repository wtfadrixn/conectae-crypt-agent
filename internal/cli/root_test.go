package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/conectae/crypt-agent/internal/app"
)

func run(args ...string) (calls []app.Options, out string, err error) {
	root := NewRoot("9.9.9", func(o app.Options) error { calls = append(calls, o); return nil })
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs(args)
	err = root.Execute()
	return calls, buf.String(), err
}

func TestDirectCommandsNeverStartInteractive(t *testing.T) {
	t.Setenv("CRYPT_AGENT_KEY_DIR", t.TempDir())
	f := filepath.Join(t.TempDir(), "a.txt")
	os.WriteFile(f, []byte("oi"), 0o644)
	for _, a := range [][]string{{"encrypt", f}, {"auto", f}, {"--help"}, {"--version"}, {"key"}} {
		calls, out, _ := run(a...)
		if len(calls) != 0 {
			t.Errorf("%v iniciou sessão interativa", a)
		}
		if strings.Contains(out, "\x1b") {
			t.Errorf("%v emitiu escapes", a)
		}
	}
	if _, out, _ := run("--version"); !strings.Contains(out, "9.9.9") {
		t.Error("versão ausente")
	}
}

func TestEncryptDecryptCommandsEndToEnd(t *testing.T) {
	t.Setenv("CRYPT_AGENT_KEY_DIR", t.TempDir())
	d := t.TempDir()
	f := filepath.Join(d, "contrato.pdf")
	os.WriteFile(f, []byte("conteúdo"), 0o644)
	if _, out, err := run("encrypt", f); err != nil || !strings.Contains(out, "Chave nova criada") {
		t.Fatalf("%v %s", err, out)
	}
	if _, err := os.Stat(f + ".age"); err != nil {
		t.Fatal("faltou .age")
	}
	os.Remove(f)
	if _, out, err := run("decrypt", f+".age"); err != nil || !strings.Contains(out, "OK descriptografado") {
		t.Fatalf("%v %s", err, out)
	}
	if b, _ := os.ReadFile(f); string(b) != "conteúdo" {
		t.Error("conteúdo difere")
	}
	// auto em arquivo inválido: erro e código de saída
	bad := filepath.Join(d, "x.age")
	os.WriteFile(bad, []byte("nada"), 0o644)
	if _, out, err := run("auto", bad); err == nil || !strings.Contains(out, "ERRO") {
		t.Errorf("deveria falhar: %v %s", err, out)
	}
	if _, out, err := run("key"); err != nil || !strings.Contains(out, "age1") || strings.Contains(out, "AGE-SECRET-KEY") {
		t.Errorf("key não pode vazar a privada: %v %s", err, out)
	}
}

func TestInteractiveEntryPoints(t *testing.T) {
	calls, _, _ := run()
	if len(calls) != 1 || calls[0].Command != "" {
		t.Errorf("%+v", calls)
	}
	calls, _, _ = run("chat", "--no-animation", "--graphics", "unicode")
	if len(calls) != 1 || calls[0].Command != "chat" || !calls[0].NoAnimation || calls[0].Graphics != "unicode" {
		t.Errorf("%+v", calls)
	}
}

func TestPasswordFlow(t *testing.T) {
	t.Setenv("CRYPT_AGENT_KEY_DIR", t.TempDir())
	d := t.TempDir()
	f := filepath.Join(d, "folha.txt")
	os.WriteFile(f, []byte("conteúdo"), 0o644)
	orig := readPassword
	defer func() { readPassword = orig }()

	answers := []string{"curta"}
	readPassword = func(string) (string, error) { a := answers[0]; answers = answers[1:]; return a, nil }
	if _, _, err := run("encrypt", "--senha", f); err == nil || !strings.Contains(err.Error(), "pelo menos") {
		t.Errorf("senha curta: %v", err)
	}
	answers = []string{"senha-forte-1", "outra-diferente"}
	if _, _, err := run("encrypt", "--senha", f); err == nil || !strings.Contains(err.Error(), "não conferem") {
		t.Errorf("confirmação: %v", err)
	}
	answers = []string{"senha-forte-1", "senha-forte-1"}
	if _, out, err := run("encrypt", "--senha", f); err != nil || !strings.Contains(out, "OK criptografado") {
		t.Fatalf("%v %s", err, out)
	}
	os.Remove(f)
	// decrypt pede a senha só quando necessário; primeiro errada, depois certa
	answers = []string{"senha-errada-99"}
	if _, out, err := run("decrypt", f+".age"); err == nil || !strings.Contains(out, "senha incorreta") {
		t.Errorf("senha errada: %v %s", err, out)
	}
	if _, err := os.Stat(f); err == nil {
		t.Error("não pode gerar saída com senha errada")
	}
	answers = []string{"senha-forte-1"}
	if _, out, err := run("decrypt", f+".age"); err != nil || !strings.Contains(out, "OK descriptografado") {
		t.Fatalf("%v %s", err, out)
	}
	if b, _ := os.ReadFile(f); string(b) != "conteúdo" {
		t.Error("conteúdo difere")
	}
	// sem terminal: erro claro, sem travar
	readPassword = func(string) (string, error) { return "", os.ErrInvalid }
	if _, _, err := run("encrypt", "--senha", f); err == nil {
		t.Error("sem terminal deve falhar")
	}
}

func TestCLIOutputSanitizesFileNames(t *testing.T) {
	t.Setenv("CRYPT_AGENT_KEY_DIR", t.TempDir())
	d := t.TempDir()
	f := filepath.Join(d, "x\x1b[31mred\x1b[0m.txt")
	if err := os.WriteFile(f, []byte("a"), 0o644); err != nil {
		t.Skip("sistema de arquivos não aceita o nome")
	}
	_, out, err := run("encrypt", f)
	if err != nil || strings.Contains(out, "\x1b") {
		t.Errorf("escape vazou para a saída: %v %q", err, out)
	}
}
