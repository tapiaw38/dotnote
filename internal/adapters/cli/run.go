package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"dotnote/internal/adapters/integrations/commandclient"
	"dotnote/internal/platform/config"
	"github.com/mattn/go-isatty"
)

type commandError struct {
	message string
	code    int
}

func (e commandError) Error() string { return e.message }

type runner struct {
	backend  Backend
	out      io.Writer
	errOut   io.Writer
	terminal bool
}

func Run(ctx context.Context, args []string, stdout, stderr *os.File) int {
	parsed, err := parse(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if parsed.help || parsed.command == "" {
		printHelp(stdout, parsed.command)
		return 0
	}
	if !Available() {
		fmt.Fprintln(stderr, "Terminal commands are not yet available on Windows.")
		return 1
	}
	profile, err := config.Resolve(parsed.profile)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	r := runner{backend: NewExecutor(profile), out: stdout, errOut: stderr, terminal: isatty.IsTerminal(stdout.Fd())}
	err = r.execute(ctx, parsed)
	if err == nil || brokenPipe(err) {
		return 0
	}
	var failure commandError
	if errors.As(err, &failure) {
		fmt.Fprintln(stderr, safeOutput(failure.message))
		return failure.code
	}
	fmt.Fprintln(stderr, safeOutput(err.Error()))
	return 1
}

func (r runner) execute(ctx context.Context, args arguments) error {
	switch args.command {
	case "ls":
		return r.list(ctx, args)
	case "cat":
		return r.cat(ctx, args)
	default:
		return commandError{message: "Unknown command: " + args.command, code: 2}
	}
}

func decodeResponse(response commandclient.Response, err error, output any) error {
	if err != nil {
		return err
	}
	if response.Error != "" {
		code := 1
		if strings.HasSuffix(response.Code, ":not-found") {
			code = 3
		}
		return commandError{message: response.Error, code: code}
	}
	return json.Unmarshal(response.Data, output)
}

func printHelp(out io.Writer, command string) {
	if command != "" {
		fmt.Fprintf(out, "Usage: dotnote %s [options]\n", command)
		return
	}
	fmt.Fprintln(out, "Usage: dotnote [--user-data-dir DIR] <command> [options]")
	fmt.Fprintln(out, "Commands: ls, cat, new, append, edit, show")
}
