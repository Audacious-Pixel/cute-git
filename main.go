package main

import (
	"fmt"
	"os"

	"github.com/Audacious-Pixel/cute-git/internal/tui"
)

func main() {
	if err := tui.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "cute-git:", err)
		os.Exit(1)
	}
}
