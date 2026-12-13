// Package brand concentra a identidade visual Conectaê no terminal:
// assets embutidos, detecção de capacidades e renderizadores dos níveis A/B/C.
package brand

import (
	"bytes"
	_ "embed"
	"errors"
	"image"
	"image/png"
	"sync"
)

// logoPNG é o PNG oficial (apenas recortado das margens transparentes; os pixels
// da marca não foram alterados). O original completo fica em assets/source/.
//
//go:embed assets/logo-conectae.png
var logoPNG []byte

// LogoPNG devolve os bytes do PNG oficial embutido.
func LogoPNG() []byte { return logoPNG }

// DecodeLogo decodifica um PNG de logo. Retorna erro para dados inválidos.
func DecodeLogo(data []byte) (image.Image, error) {
	if len(data) == 0 {
		return nil, errors.New("brand: imagem vazia")
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("brand: PNG inválido: " + err.Error())
	}
	return img, nil
}

var (
	logoOnce sync.Once
	logoImg  image.Image
	logoErr  error
)

// Logo devolve a imagem oficial decodificada (cache).
func Logo() (image.Image, error) {
	logoOnce.Do(func() { logoImg, logoErr = DecodeLogo(logoPNG) })
	return logoImg, logoErr
}

var (
	gridMu    sync.Mutex
	gridCache = map[int]*Grid{}
)

// LogoGrid rasteriza a logo oficial para a largura (em colunas) pedida, com cache.
func LogoGrid(cols int) (*Grid, error) {
	gridMu.Lock()
	defer gridMu.Unlock()
	if g, ok := gridCache[cols]; ok {
		return g, nil
	}
	img, err := Logo()
	if err != nil {
		return nil, err
	}
	g, err := Rasterize(img, cols)
	if err != nil {
		return nil, err
	}
	gridCache[cols] = g
	return g, nil
}
