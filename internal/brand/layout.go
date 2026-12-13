package brand

// Class é o layout responsivo.
type Class int

const (
	ClassTiny   Class = iota // sem espaço útil
	ClassSmall               // marca simplificada + comandos essenciais
	ClassMedium              // logo reduzida + informações compactas
	ClassLarge               // logo centralizada + status + menu
)

// ClassFor escolhe o layout para a janela w×h.
func ClassFor(w, h int) Class {
	switch {
	case w >= 90 && h >= 28:
		return ClassLarge
	case w >= 52 && h >= 16:
		return ClassMedium
	case w >= 24 && h >= 8:
		return ClassSmall
	default:
		return ClassTiny
	}
}

// LogoCols devolve a largura (colunas) da logo Unicode para a classe/largura.
func LogoCols(c Class, w int) int {
	switch c {
	case ClassLarge:
		return min(w-4, 84)
	case ClassMedium:
		return min(w-4, 56)
	default:
		return 0
	}
}
