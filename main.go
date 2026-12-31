//go:build !bindings

package main

import (
	"context"
	"embed"
	"fmt"
	"io"
	"os"
	"slices"

	"dotnote/internal/adapters/agentunix"
	"dotnote/internal/adapters/cli"
	"dotnote/internal/adapters/mcpserver"
	wailsadapter "dotnote/internal/adapters/wails"
	"dotnote/internal/platform/config"
	"dotnote/internal/platform/version"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

func parseLaunchArgs(args []string) (remaining []string, captureMode bool) {
	for _, arg := range args {
		switch {
		case arg == "--capture":
			captureMode = true
		case arg == "--quick-note", arg == "--toggle-window":
		default:
			remaining = append(remaining, arg)
		}
	}
	return remaining, captureMode
}

func printVersion(args []string, out io.Writer) bool {
	if !slices.Contains(args, "--version") {
		return false
	}
	fmt.Fprintln(out, version.Version)
	return true
}

func main() {
	attachParentConsole()
	args := os.Args[1:]
	if open, handled, err := cli.ExtractOpen(args); handled {
		if err != nil {
			fmt.Fprintln(os.Stderr, "Dotnote:", err)
			os.Exit(2)
		}
		profile, err := config.Resolve(open.ProfileArgs)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Dotnote:", err)
			os.Exit(2)
		}
		link, err := cli.ResolveOpen(context.Background(), profile, open.Reference)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Dotnote:", err)
			os.Exit(cli.ExitCode(err))
		}
		os.Args = []string{os.Args[0], link}
		if err := wailsadapter.Run(assets, appIcon, profile, link); err != nil {
			fmt.Fprintln(os.Stderr, "Dotnote:", err)
			os.Exit(1)
		}
		return
	}
	if printVersion(args, os.Stdout) {
		return
	}
	if len(args) > 0 && args[0] == "mcp" && !cli.HelpRequested(args[1:]) {
		if err := runMCP(args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "Dotnote MCP:", err)
			os.Exit(1)
		}
		return
	}
	if cli.Wants(args) {
		os.Exit(cli.Run(context.Background(), args, os.Stdin, os.Stdout, os.Stderr))
	}
	remaining, captureMode := parseLaunchArgs(args)
	profile, err := config.Resolve(remaining)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Dotnote:", err)
		os.Exit(2)
	}
	if captureMode {
		if err := wailsadapter.RunCapture(assets, appIcon, profile); err != nil {
			fmt.Fprintln(os.Stderr, "Dotnote:", err)
			os.Exit(1)
		}
		return
	}
	if err := wailsadapter.Run(assets, appIcon, profile); err != nil {
		fmt.Fprintln(os.Stderr, "Dotnote:", err)
		os.Exit(1)
	}
}

func runMCP(args []string) error {
	profile, err := config.Resolve(args)
	if err != nil {
		return err
	}
	server := mcpserver.New(agentunix.SocketPath(profile.Dir), "")
	return server.Run(context.Background())
}
