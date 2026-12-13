// Package safe reúne proteções de segurança do processo: sanitização de texto
// exibido no terminal, endurecimento do processo e permissões de arquivos sensíveis.
package safe

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Text neutraliza qualquer caractere de controle antes de exibir texto de origem
// externa (nomes de arquivo, mensagens de erro) no terminal. Nomes de arquivo podem
// conter ESC/CSI/OSC e caracteres bidirecionais capazes de reescrever a tela,
// falsificar linhas do log ou disfarçar extensões.
func Text(s string) string {
	if s == "" {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		switch {
		case r == utf8.RuneError && size <= 1:
			b.WriteByte('?')
		case r == '\t' || r == '\n' || r == '\r':
			b.WriteByte(' ')
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r), r == '\u2028', r == '\u2029':
			b.WriteByte('?')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Wipe zera um buffer de bytes (melhor esforço: Go não garante apagar cópias de strings).
func Wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// WipeRunes zera um buffer de runes.
func WipeRunes(r []rune) {
	for i := range r {
		r[i] = 0
	}
}
