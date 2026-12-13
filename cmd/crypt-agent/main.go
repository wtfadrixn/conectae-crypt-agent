package main

import (
	"fmt"
	"os"

	"github.com/conectae/crypt-agent/internal/app"
	"github.com/conectae/crypt-agent/internal/cli"
	"github.com/conectae/crypt-agent/internal/safe"
)

var version = "0.1.0-dev"

func main() {
	safe.Harden()
	if err := cli.NewRoot(version, app.Interactive).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
