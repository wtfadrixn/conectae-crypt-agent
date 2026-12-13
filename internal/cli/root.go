// Package cli define os comandos (Cobra).
package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/conectae/crypt-agent/internal/app"
	"github.com/conectae/crypt-agent/internal/crypt"
	"github.com/conectae/crypt-agent/internal/safe"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// Runner executa a sessão interativa (injetável para testes).
type Runner func(app.Options) error

func identity() (*identityBox, error) {
	dir, err := crypt.KeyDir()
	if err != nil {
		return nil, err
	}
	id, created, err := crypt.LoadOrCreateIdentity(dir)
	if err != nil {
		return nil, err
	}
	return &identityBox{id: id, dir: dir, created: created}, nil
}

// readPassword lê a senha sem eco (substituível em testes).
var readPassword = func(prompt string) (string, error) {
	fmt.Fprint(os.Stderr, prompt)
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", fmt.Errorf("a senha só pode ser digitada em um terminal interativo")
	}
	return string(b), nil
}

func askNewPassword() (string, error) {
	p1, err := readPassword("Senha (mín. 8 caracteres): ")
	if err != nil {
		return "", err
	}
	if err := crypt.ValidatePassword(p1); err != nil {
		return "", err
	}
	p2, err := readPassword("Repita a senha: ")
	if err != nil {
		return "", err
	}
	if p1 != p2 {
		return "", fmt.Errorf("as senhas não conferem")
	}
	return p1, nil
}

// process executa op ("encrypt"|"decrypt"|"auto") em cada arquivo, saída ao lado do original.
// usePass pede uma senha nova para criptografar; ao abrir arquivos protegidos a senha é pedida quando necessário.
func process(cmd *cobra.Command, op string, files []string, usePass bool) error {
	box, err := identity()
	if err != nil {
		return err
	}
	if box.created {
		fmt.Fprintf(cmd.OutOrStdout(), "Chave nova criada em %s (faça backup!)\n", safe.Text(crypt.KeyPath(box.dir)))
	}
	pw := ""
	if usePass && op != "decrypt" {
		if pw, err = askNewPassword(); err != nil {
			return err
		}
	}
	failed := 0
	for _, f := range files {
		out := filepath.Dir(f)
		encrypting := op == "encrypt" || (op == "auto" && !strings.EqualFold(filepath.Ext(f), crypt.Ext))
		what := "descriptografado"
		if encrypting {
			what = "criptografado"
		}
		run := func() (string, error) {
			if encrypting {
				return crypt.Encrypt(f, crypt.Options{ID: box.id, Password: pw}, out)
			}
			return crypt.Decrypt(f, crypt.Options{ID: box.id, Password: pw}, out)
		}
		dst, err := run()
		if errors.Is(err, crypt.ErrNeedsPassword) && pw == "" {
			fmt.Fprintf(cmd.OutOrStdout(), "%s está protegido por senha.\n", safe.Text(filepath.Base(f)))
			if p, perr := readPassword("Senha: "); perr == nil {
				pw = p
				dst, err = run()
			}
		}
		if err != nil {
			failed++
			fmt.Fprintf(cmd.OutOrStdout(), "ERRO %s: %s\n", safe.Text(filepath.Base(f)), safe.Text(err.Error()))
			continue
		}
		fmt.Fprintf(cmd.OutOrStdout(), "OK %s %s -> %s\n", what, safe.Text(filepath.Base(f)), safe.Text(dst))
	}
	if failed > 0 {
		return fmt.Errorf("%d arquivo(s) com erro", failed)
	}
	return nil
}

// NewRoot monta a árvore de comandos.
func NewRoot(version string, run Runner) *cobra.Command {
	var noAnim bool
	var graphics string
	root := &cobra.Command{
		Use:           "crypt-agent",
		Short:         "Conectaê Crypt Agent — coloque um arquivo na pasta e ele é criptografado/descriptografado",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(c *cobra.Command, _ []string) error {
			return run(app.Options{Command: "", NoAnimation: noAnim, Graphics: graphics, Version: version})
		},
	}
	root.PersistentFlags().BoolVar(&noAnim, "no-animation", false, "desativa a animação de abertura")
	root.PersistentFlags().StringVar(&graphics, "graphics", "auto", "render da marca: auto|kitty|iterm2|sixel|unicode|ascii")

	root.AddCommand(&cobra.Command{
		Use:   "chat",
		Short: "Abre o painel interativo",
		RunE: func(*cobra.Command, []string) error {
			return run(app.Options{Command: "chat", NoAnimation: noAnim, Graphics: graphics, Version: version})
		},
	})
	for _, c := range []struct{ name, short string }{
		{"encrypt", "Criptografa arquivos (gera <arquivo>.age ao lado do original)"},
		{"decrypt", "Descriptografa arquivos .age (gera o arquivo ao lado)"},
		{"auto", "Criptografa arquivos comuns e descriptografa os .age"},
	} {
		name := c.name
		sub := &cobra.Command{
			Use:   name + " <arquivo>...",
			Short: c.short,
			Args:  cobra.MinimumNArgs(1),
		}
		var usePass bool
		sub.RunE = func(cmd *cobra.Command, args []string) error { return process(cmd, name, args, usePass) }
		if name != "decrypt" {
			sub.Flags().BoolVar(&usePass, "senha", false, "protege com senha (pedida sem eco, 2x) em vez da chave")
		}
		root.AddCommand(sub)
	}
	root.AddCommand(&cobra.Command{
		Use:   "key",
		Short: "Mostra onde está a chave e a chave pública (a privada nunca é exibida)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			box, err := identity()
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Arquivo da chave: %s\nChave pública:    %s\n", crypt.KeyPath(box.dir), box.id.Recipient())
			return nil
		},
	})
	return root
}
