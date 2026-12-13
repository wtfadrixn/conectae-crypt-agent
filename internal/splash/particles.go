package splash

import (
	"math"
	"math/rand"

	"github.com/conectae/crypt-agent/internal/brand"
)

// Particle parte de uma posição dispersa e converge ao pixel-alvo da logo real.
type Particle struct {
	TX, TY int
	SX, SY float64
	Delay  float64
	Target brand.Pixel
}

// NewParticles cria uma partícula por pixel aceso da grade (matriz derivada da
// logo oficial). A dispersão é determinística (seed) para ser testável.
func NewParticles(g *brand.Grid, seed int64) []Particle {
	rng := rand.New(rand.NewSource(seed))
	var ps []Particle
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			p := g.At(x, y)
			if !p.On {
				continue
			}
			ps = append(ps, Particle{
				TX: x, TY: y, Target: p,
				SX:    rng.Float64()*float64(g.W+16) - 8,
				SY:    rng.Float64()*float64(g.H+8) - 4,
				Delay: rng.Float64() * 0.35,
			})
		}
	}
	return ps
}

func clamp01(v float64) float64      { return math.Max(0, math.Min(1, v)) }
func easeOutCubic(t float64) float64 { t = 1 - clamp01(t); return 1 - t*t*t }

func lerpU8(a, b uint8, t float64) uint8 {
	return uint8(float64(a) + (float64(b)-float64(a))*clamp01(t))
}

var gray = brand.Pixel{On: true, R: 0x8A, G: 0x8A, B: 0x8A}

// Scatter mostra a fração f das partículas nas posições iniciais (fase particles).
func Scatter(ps []Particle, w, h int, f float64) *brand.Grid {
	g := &brand.Grid{W: w, H: h, P: make([]brand.Pixel, w*h)}
	n := int(clamp01(f) * float64(len(ps)))
	for i := 0; i < n; i++ {
		plot(g, int(math.Round(ps[i].SX)), int(math.Round(ps[i].SY)), gray)
	}
	return g
}

// Form move as partículas rumo ao alvo (t em [0,1]) e funde a cor cinza → cor real.
func Form(ps []Particle, w, h int, t float64) *brand.Grid {
	g := &brand.Grid{W: w, H: h, P: make([]brand.Pixel, w*h)}
	for _, p := range ps {
		k := easeOutCubic((t - p.Delay) / (1 - p.Delay))
		x := p.SX + (float64(p.TX)-p.SX)*k
		y := p.SY + (float64(p.TY)-p.SY)*k
		px := brand.Pixel{On: true, Lime: p.Target.Lime, Accent: p.Target.Accent,
			R: lerpU8(gray.R, p.Target.R, k), G: lerpU8(gray.G, p.Target.G, k), B: lerpU8(gray.B, p.Target.B, k)}
		plot(g, int(math.Round(x)), int(math.Round(y)), px)
	}
	return g
}

// Reveal devolve a logo final; o símbolo acima do "ê" recebe um brilho suave
// (pulso limitado a ~45% para evitar flashes intensos).
func Reveal(src *brand.Grid, u float64) *brand.Grid {
	g := &brand.Grid{W: src.W, H: src.H, P: append([]brand.Pixel(nil), src.P...)}
	pulse := 0.45 * math.Sin(math.Pi*clamp01(u))
	for i := range g.P {
		if g.P[i].On && g.P[i].Accent {
			g.P[i].R = lerpU8(g.P[i].R, 0xF2, pulse)
			g.P[i].G = lerpU8(g.P[i].G, 0xFF, pulse)
			g.P[i].B = lerpU8(g.P[i].B, 0x9A, pulse)
		}
	}
	return g
}

func plot(g *brand.Grid, x, y int, p brand.Pixel) {
	if x < 0 || y < 0 || x >= g.W || y >= g.H {
		return
	}
	g.P[y*g.W+x] = p
}
