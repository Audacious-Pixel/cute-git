package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/Audacious-Pixel/cute-git/internal/tui"
)

// Build-time overridable via:
//   go build -ldflags "-X main.version=1.2.3 -X main.commit=abc1234 -X main.date=2026-05-11"
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

const usage = `cute-git — a cute terminal UI for your daily git workflow

Usage:
  cute-git [flags] [command]

Commands:
  version       Print version information and exit

Flags:
  -h, --help     Show this help and exit
  -v, --version  Print version information and exit

Run cute-git without arguments to launch the TUI.
`

func main() {
	var (
		showVersion bool
		showHelp    bool
	)
	flag.BoolVar(&showVersion, "version", false, "print version and exit")
	flag.BoolVar(&showVersion, "v", false, "print version and exit (shorthand)")
	flag.BoolVar(&showVersion, "V", false, "print version and exit (uppercase shorthand)")
	flag.BoolVar(&showHelp, "help", false, "show help and exit")
	flag.BoolVar(&showHelp, "h", false, "show help and exit (shorthand)")
	flag.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	flag.Parse()

	if showHelp {
		fmt.Print(usage)
		return
	}

	if showVersion || (flag.NArg() > 0 && flag.Arg(0) == "version") {
		printVersion()
		return
	}

	if flag.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "cute-git: unknown command %q\n\n", flag.Arg(0))
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}

	if err := tui.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "cute-git:", err)
		os.Exit(1)
	}
}

func printVersion() {
	fmt.Printf("cute-git version %s", version)
	parts := make([]string, 0, 2)
	if commit != "none" && commit != "" {
		parts = append(parts, "commit "+commit)
	}
	if date != "unknown" && date != "" {
		parts = append(parts, "built "+date)
	}
	if len(parts) > 0 {
		fmt.Print(" (")
		for i, p := range parts {
			if i > 0 {
				fmt.Print(", ")
			}
			fmt.Print(p)
		}
		fmt.Print(")")
	}
	fmt.Println()
}
