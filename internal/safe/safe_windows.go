//go:build windows

package safe

import (
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
)

// Harden: sem ajustes globais no Windows (o binário é estático, sem DLLs próprias).
func Harden() {}

// Protect remove permissões herdadas e concede acesso total só ao usuário atual
// (icacls; não exige administrador). Melhor esforço: devolve erro se falhar.
func Protect(path string, dir bool) error {
	u, err := user.Current()
	if err != nil {
		return err
	}
	grant := u.Username + ":F"
	if dir {
		grant = u.Username + ":(OI)(CI)F"
	}
	icacls := filepath.Join(os.Getenv("SystemRoot"), "System32", "icacls.exe")
	return exec.Command(icacls, path, "/inheritance:r", "/grant:r", grant).Run()
}

// TooOpen: no Windows a verificação fina de ACL não é feita aqui.
func TooOpen(string) bool { return false }
