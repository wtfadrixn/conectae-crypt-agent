package brand

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"github.com/blacktop/go-termimg"
)

func toTermimg(p Protocol) (termimg.Protocol, error) {
	switch p {
	case ProtoKitty:
		return termimg.Kitty, nil
	case ProtoITerm2:
		return termimg.ITerm2, nil
	case ProtoSixel:
		return termimg.Sixel, nil
	}
	return termimg.Unsupported, errors.New("brand: protocolo gráfico desconhecido")
}

// FitCells calcula a caixa (colunas×linhas) que contém a imagem imgW×imgH sem
// distorcer, dado o tamanho de célula em pixels (cw×ch) e o espaço disponível.
func FitCells(imgW, imgH, cw, ch, availCols, availRows int) (cols, rows int) {
	if imgW <= 0 || imgH <= 0 || cw <= 0 || ch <= 0 || availCols < 1 || availRows < 1 {
		return 0, 0
	}
	cols = availCols
	rows = (cols*cw*imgH + imgW*ch - 1) / (imgW * ch) // teto
	if rows > availRows {
		rows = availRows
		cols = rows * ch * imgW / (imgH * cw)
	}
	if cols < 1 || rows < 1 {
		return 0, 0
	}
	return cols, rows
}

// ShowLogoImage desenha o PNG oficial centralizado em stdout (Nível A).
// Deve ser chamado FORA do Bubble Tea. Qualquer falha devolve erro para que o
// chamador use o fallback Unicode; nunca derruba o agente.
func ShowLogoImage(proto Protocol, termW, termH int) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("brand: falha gráfica: %v", r)
		}
	}()
	tp, err := toTermimg(proto)
	if err != nil {
		return err
	}
	src, err := Logo()
	if err != nil {
		return err
	}
	b := src.Bounds()
	cw, ch, ferr := termimg.QueryTerminalFeatures().GetTerminalFontSize()
	if ferr != nil || cw <= 0 || ch <= 0 {
		cw, ch = 8, 16
	}
	cols, rows := FitCells(b.Dx(), b.Dy(), cw, ch, min(termW-4, 90), termH-4)
	if cols == 0 {
		return errors.New("brand: terminal pequeno demais para imagem")
	}
	img, err := termimg.From(bytes.NewReader(LogoPNG()))
	if err != nil {
		return err
	}
	top := (termH-rows)/2 + 1
	left := (termW-cols)/2 + 1
	fmt.Fprint(os.Stdout, "\x1b[2J\x1b[H")
	fmt.Fprintf(os.Stdout, "\x1b[%d;%dH", top, left)
	return img.Protocol(tp).Size(cols, rows).Scale(termimg.ScaleFit).Print()
}

// ClearImages limpa imagens Kitty remanescentes (no-op nos outros protocolos).
func ClearImages(proto Protocol) {
	if proto == ProtoKitty {
		_ = termimg.ClearAll()
	}
}
