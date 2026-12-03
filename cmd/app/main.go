package main

import (
	"fmt"
	"os"

	cli "github.com/DanteDev2102/Glyph/internal/cli"
)

func main() {
	app, err := cli.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	if err := app.Root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
