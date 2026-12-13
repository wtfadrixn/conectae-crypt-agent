//go:build linux

package safe

import "syscall"

// hardenOS impede core dumps e leitura de memória por ptrace de outros processos
// do mesmo usuário (PR_SET_DUMPABLE=0), onde ficam a chave e a senha.
func hardenOS() {
	const prSetDumpable = 4
	_, _, _ = syscall.RawSyscall(syscall.SYS_PRCTL, prSetDumpable, 0, 0)
}
