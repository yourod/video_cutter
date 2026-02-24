package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
)

type Deps struct {
	Out io.Writer
	Err io.Writer
}

type Runner interface {
	Version() string
	File() string
}

func Run(ctx context.Context, deps Deps, r Runner, argv []string) error {
	if deps.Out == nil || deps.Err == nil {
		return newExit(1, errors.New("cli deps: Out/Err must be set"))
	}

	global := newGlobalFlagSet(deps.Err)
	verbose := global.Bool("v", false, "verbose output")
	showVersion := global.Bool("version", false, "print version and exit")

	if err := global.Parse(argv); err != nil {
		return newExit(2, fmt.Errorf("%w, %v", ErrUsage, err))
	}

	if *showVersion {
		fmt.Fprintln(deps.Out, r.Version())
		return nil
	}

	args := global.Args()
	if len(args) == 0 {
		global.Usage()
		return newExit(2, fmt.Errorf("%w: missing command", ErrUsage))
	}

	if *verbose {
		fmt.Fprintln(deps.Err, "verbose: enabled")
	}

	cmd := args[0]

	switch cmd {
	case "version":
		fmt.Fprintln(deps.Out, r.Version())
		return nil
	case "f":
		fmt.Fprintln(deps.Out, "example -f file pls")
		return nil
	case "-h", "--help", "help":
		global.Usage()
		return nil
	default:
		fmt.Fprintf(deps.Err, "unknown command: %s\n\n", cmd)
		global.Usage()
		return newExit(2, fmt.Errorf("%w: unknown command %q", ErrUsage, cmd))
	}
}
