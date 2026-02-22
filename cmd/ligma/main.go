package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"ligma/internal/cli"
	"ligma/internal/spdx"
	"ligma/internal/writeout"
)

var buildDispatcher = func() *cli.Dispatcher {
	client := spdx.NewClient()
	writer := writeout.NewFileWriter()
	return cli.NewDispatcher(client, writer)
}

func main() {
	os.Exit(execute(os.Args[1:], buildDispatcher(), os.Stdout, os.Stderr))
}

func execute(args []string, dispatcher *cli.Dispatcher, stdout io.Writer, stderr io.Writer) int {
	result := dispatcher.Dispatch(context.Background(), args)
	if result.Stdout != "" {
		fmt.Fprintln(stdout, result.Stdout)
	}
	if result.Stderr != "" {
		fmt.Fprintln(stderr, result.Stderr)
	}
	return result.ExitCode
}
