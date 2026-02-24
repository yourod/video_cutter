package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

var (
	ErrUsage = errors.New("Usage error")
)

type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string { return e.Err.Error() }
func (e *ExitError) Unwrap() error { return e.Err }

func newExit(code int, err error) error {
	return &ExitError{Code: code, Err: err}
}

func usageHeader(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  cli [global flags] <command> [command flags]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Commands:")
	fmt.Fprintln(w, "  version    print version")
	fmt.Fprintln(w, "  -f         print file")
	fmt.Fprintln(w, "")
}

func newGlobalFlagSet(errOut io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet("cli", flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.Usage = func() {
		usageHeader(errOut)
		fmt.Fprintln(errOut, "Global flags:")
		fs.PrintDefaults()
	}
	return fs
}
