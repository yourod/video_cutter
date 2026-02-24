package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/yourod/video_cutter/internal/app"
	"github.com/yourod/video_cutter/internal/cli"
)

func main() {
	deps := cli.Deps{
		Out: os.Stdout,
		Err: os.Stderr,
	}
	a := app.New(app.Deps{})

	err := cli.Run(context.Background(), deps, a, os.Args[1:])
	if err == nil {
		return
	}

	code := 1
	var ee *cli.ExitError
	if errors.As(err, &ee) {
		code = ee.Code
		fmt.Fprintln(os.Stderr, ee.Err)
	} else {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(code)
}
