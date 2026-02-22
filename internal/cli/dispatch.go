package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"ligma/internal/exitcode"
	"ligma/internal/spdx"
	"ligma/internal/writeout"
)

type SPDXService interface {
	FetchIndex(ctx context.Context) (spdx.LicenseIndex, error)
	ResolveCanonicalID(ctx context.Context, rawID string) (string, error)
	FetchDetail(ctx context.Context, canonicalID string) (spdx.LicenseDocument, error)
}

type OutputWriter interface {
	WriteLicenseText(dirArg string, canonicalID string, text string) (string, error)
}

type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

type Dispatcher struct {
	spdx   SPDXService
	writer OutputWriter
}

func NewDispatcher(spdxService SPDXService, writer OutputWriter) *Dispatcher {
	return &Dispatcher{
		spdx:   spdxService,
		writer: writer,
	}
}

func (d *Dispatcher) Dispatch(ctx context.Context, args []string) Result {
	if len(args) == 0 {
		return d.usageError("missing command")
	}

	switch args[0] {
	case "help":
		if len(args) != 1 {
			return d.usageError("help does not accept arguments")
		}
		return Result{Stdout: HelpText("ligma"), ExitCode: exitcode.Success}
	case "ls":
		return d.handleLS(ctx, args[1:])
	case "get":
		return d.handleGet(ctx, args[1:])
	case "write":
		return d.handleWrite(ctx, args[1:])
	default:
		return d.usageError(fmt.Sprintf("unknown command %q", args[0]))
	}
}

func (d *Dispatcher) handleLS(ctx context.Context, args []string) Result {
	if len(args) != 0 {
		return d.usageError("ls does not accept arguments")
	}
	index, err := d.spdx.FetchIndex(ctx)
	if err != nil {
		return sourceError(err)
	}
	return Result{
		Stdout:   strings.Join(spdx.ExtractSortedIDs(index), "\n"),
		ExitCode: exitcode.Success,
	}
}

func (d *Dispatcher) handleGet(ctx context.Context, args []string) Result {
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
		return d.usageError("get requires <ID>")
	}

	canonicalID, err := d.spdx.ResolveCanonicalID(ctx, args[0])
	if err != nil {
		return mapLookupOrSourceError(err)
	}
	detail, err := d.spdx.FetchDetail(ctx, canonicalID)
	if err != nil {
		return sourceError(err)
	}
	return Result{Stdout: detail.LicenseText, ExitCode: exitcode.Success}
}

func (d *Dispatcher) handleWrite(ctx context.Context, args []string) Result {
	if len(args) < 1 || len(args) > 2 || strings.TrimSpace(args[0]) == "" {
		return d.usageError("write requires <ID> [path]")
	}

	dir := ""
	if len(args) == 2 {
		dir = args[1]
	}

	canonicalID, err := d.spdx.ResolveCanonicalID(ctx, args[0])
	if err != nil {
		return mapLookupOrSourceError(err)
	}
	detail, err := d.spdx.FetchDetail(ctx, canonicalID)
	if err != nil {
		return sourceError(err)
	}
	path, err := d.writer.WriteLicenseText(dir, canonicalID, detail.LicenseText)
	if err != nil {
		if errors.Is(err, writeout.ErrInvalidTarget) {
			return Result{Stderr: "file write failure: invalid target directory", ExitCode: exitcode.WriteFailure}
		}
		return Result{Stderr: "file write failure", ExitCode: exitcode.WriteFailure}
	}

	return Result{
		Stdout:   path,
		ExitCode: exitcode.Success,
	}
}

func (d *Dispatcher) usageError(reason string) Result {
	return Result{
		Stderr:   fmt.Sprintf("invalid usage: %s\n\n%s", reason, HelpText("ligma")),
		ExitCode: exitcode.InvalidUsage,
	}
}

func mapLookupOrSourceError(err error) Result {
	if errors.Is(err, spdx.ErrUnknownID) {
		return Result{Stderr: "unknown license ID", ExitCode: exitcode.UnknownID}
	}
	return sourceError(err)
}

func sourceError(err error) Result {
	if err == nil {
		return Result{Stderr: "source access failure", ExitCode: exitcode.SourceFailure}
	}
	return Result{Stderr: fmt.Sprintf("source access failure: %v", err), ExitCode: exitcode.SourceFailure}
}
