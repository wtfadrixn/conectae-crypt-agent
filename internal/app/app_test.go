package app

import "testing"

func envOf(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestShouldSplash(t *testing.T) {
	tty := Invocation{StdoutTTY: true, StdinTTY: true, Env: envOf(map[string]string{"TERM": "xterm"})}
	cases := []struct {
		name string
		mod  func(Invocation) Invocation
		want bool
	}{
		{"raiz interativa", func(i Invocation) Invocation { return i }, true},
		{"chat", func(i Invocation) Invocation { i.Command = "chat"; return i }, true},
		{"encrypt", func(i Invocation) Invocation { i.Command = "encrypt"; return i }, false},
		{"decrypt", func(i Invocation) Invocation { i.Command = "decrypt"; return i }, false},
		{"--no-animation", func(i Invocation) Invocation { i.NoAnimation = true; return i }, false},
		{"stdout redirecionado", func(i Invocation) Invocation { i.StdoutTTY = false; return i }, false},
		{"stdin pipe", func(i Invocation) Invocation { i.StdinTTY = false; return i }, false},
		{"já exibida", func(i Invocation) Invocation {
			i.Env = envOf(map[string]string{"CONECTAE_SPLASH_SHOWN": "1"})
			return i
		}, false},
		{"movimento reduzido", func(i Invocation) Invocation { i.Env = envOf(map[string]string{"REDUCE_MOTION": "1"}); return i }, false},
		{"dumb", func(i Invocation) Invocation { i.Env = envOf(map[string]string{"TERM": "dumb"}); return i }, false},
	}
	for _, c := range cases {
		if got := ShouldSplash(c.mod(tty)); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}
