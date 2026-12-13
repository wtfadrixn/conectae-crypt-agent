//go:build !windows

package safe

import (
	"os"
	"syscall"
)

// Harden restringe o processo: arquivos novos só para o dono (umask 077).
func Harden() {
	syscall.Umask(0o077)
	hardenOS()
}

// Protect deixa o caminho acessível só ao dono (0600 arquivo, 0700 pasta).
func Protect(path string, dir bool) error {
	mode := os.FileMode(0o600)
	if dir {
		mode = 0o700
	}
	return os.Chmod(path, mode)
}

// TooOpen informa se o arquivo é acessível por grupo/outros.
func TooOpen(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().Perm()&0o077 != 0
}
