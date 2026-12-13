package brand

import (
	"errors"
	"image"
	"image/color"
	"math"
)

// Pixel é um "pixel" da grade da logo.
type Pixel struct {
	On      bool
	Lime    bool // parte verde-lima
	Accent  bool // símbolo acima do "ê"
	R, G, B uint8
}

// Grid é a logo reduzida: W×H pixels (H par; cada célula de terminal = 2 pixels verticais).
type Grid struct {
	W, H int
	P    []Pixel
}

// At devolve o pixel (x,y); fora dos limites devolve o zero value.
func (g *Grid) At(x, y int) Pixel {
	if x < 0 || y < 0 || x >= g.W || y >= g.H {
		return Pixel{}
	}
	return g.P[y*g.W+x]
}

// Count devolve quantos pixels estão acesos.
func (g *Grid) Count() (n int) {
	for _, p := range g.P {
		if p.On {
			n++
		}
	}
	return
}

// Rasterize reduz a imagem oficial a uma grade com `cols` pixels de largura,
// preservando a proporção (pixel quadrado = meio-bloco do terminal).
// Usa média por área ponderada pela transparência, a partir dos pixels reais.
func Rasterize(img image.Image, cols int) (*Grid, error) {
	if img == nil {
		return nil, errors.New("brand: imagem nula")
	}
	if cols < 4 {
		return nil, errors.New("brand: largura insuficiente")
	}
	b := img.Bounds()
	bw, bh := b.Dx(), b.Dy()
	if bw <= 0 || bh <= 0 {
		return nil, errors.New("brand: imagem sem área")
	}
	h := int(math.Round(float64(cols) * float64(bh) / float64(bw)))
	if h < 2 {
		h = 2
	}
	if h%2 == 1 {
		h++
	}
	nrgba, fast := img.(*image.NRGBA)
	g := &Grid{W: cols, H: h, P: make([]Pixel, cols*h)}
	for y := 0; y < h; y++ {
		y0 := b.Min.Y + y*bh/h
		y1 := b.Min.Y + (y+1)*bh/h
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < cols; x++ {
			x0 := b.Min.X + x*bw/cols
			x1 := b.Min.X + (x+1)*bw/cols
			if x1 <= x0 {
				x1 = x0 + 1
			}
			var sa, sr, sg, sb float64
			n := 0
			for py := y0; py < y1; py++ {
				for px := x0; px < x1; px++ {
					var r, gg, bb, a uint8
					if fast {
						i := nrgba.PixOffset(px, py)
						r, gg, bb, a = nrgba.Pix[i], nrgba.Pix[i+1], nrgba.Pix[i+2], nrgba.Pix[i+3]
					} else {
						c := color.NRGBAModel.Convert(img.At(px, py)).(color.NRGBA)
						r, gg, bb, a = c.R, c.G, c.B, c.A
					}
					n++
					if a < 16 { // ruído de alfa do PNG original
						continue
					}
					af := float64(a)
					sa += af
					sr += float64(r) * af
					sg += float64(gg) * af
					sb += float64(bb) * af
				}
			}
			if n == 0 || sa == 0 {
				continue
			}
			cov := sa / (float64(n) * 255)
			if cov < 0.40 {
				continue
			}
			r, gg, bb := uint8(sr/sa), uint8(sg/sa), uint8(sb/sa)
			g.P[y*cols+x] = Pixel{On: true, Lime: int(gg)-int(bb) > 60, R: r, G: gg, B: bb}
		}
	}
	// Símbolo acima do "ê": pixels verde-lima na faixa superior direita da marca.
	for y := 0; y < h; y++ {
		for x := 0; x < cols; x++ {
			p := &g.P[y*cols+x]
			if p.On && p.Lime && float64(y) < 0.46*float64(h) && float64(x) > 0.78*float64(cols) {
				p.Accent = true
			}
		}
	}
	if g.Count() == 0 {
		return nil, errors.New("brand: imagem totalmente transparente")
	}
	return g, nil
}
