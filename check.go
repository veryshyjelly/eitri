package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/veryshyjelly/eitri/core"
	"github.com/veryshyjelly/eitri/internal/display"
)

func loadProblem(path string) (core.Info, error) {
	if path == "-" {
		return core.ReadProblem(os.Stdin)
	}
	f, err := os.Open(path)
	if err != nil {
		return core.Info{}, err
	}
	defer f.Close()
	return core.ReadProblem(f)
}

// A failed verdict has already been reported to stdout. Setup failures instead
// go to stderr and never look like a successful check to scripts.
var errCheckFailed = errors.New("sample check failed")

type report struct {
	Name   string       `json:"name"`
	Status core.Status  `json:"status"`
	Error  string       `json:"error,omitempty"`
	Cases  []caseReport `json:"cases"`
}
type caseReport struct {
	Case      int         `json:"case"`
	Status    core.Status `json:"status"`
	Seconds   float64     `json:"seconds"`
	MemoryKiB uint64      `json:"memoryKiB,omitempty"`
	Detail    string      `json:"detail,omitempty"`
}

func check(ctx context.Context, app core.App, out io.Writer, asJSON bool) error {
	if app.Interactive {
		return errors.New("interactive judging is not supported")
	}
	if len(app.Tests) == 0 {
		return errors.New("problem has no samples to check")
	}
	tests, err := app.Run(ctx)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	result := report{Name: app.Title, Status: core.GetFinalStatus(tests), Cases: make([]caseReport, len(tests))}
	if err != nil {
		result.Error = diagnostic(err.Error())
	}
	for i, t := range tests {
		c := caseReport{Case: i + 1, Status: t.Status, Seconds: t.Time, MemoryKiB: t.Memory}
		switch t.Status {
		case core.WrongAnswer:
			c.Detail = t.Difference()
		case core.RuntimeError, core.TimeLimitExceeded:
			c.Detail = diagnostic(t.Error)
		}
		result.Cases[i] = c
	}
	if asJSON {
		if err := json.NewEncoder(out).Encode(result); err != nil {
			return err
		}
	} else {
		var b strings.Builder
		fmt.Fprintf(&b, "%s · %s\n", result.Status, result.Name)
		if result.Error != "" {
			fmt.Fprintln(&b, result.Error)
		}
		for _, c := range result.Cases {
			fmt.Fprintf(&b, "  #%d  %-3s  %.3fs", c.Case, c.Status, c.Seconds)
			if c.Detail != "" {
				fmt.Fprintf(&b, "  %s", c.Detail)
			}
			b.WriteByte('\n')
		}
		if _, err := io.WriteString(out, b.String()); err != nil {
			return err
		}
	}
	if result.Status != core.Accepted || err != nil {
		return errCheckFailed
	}
	return nil
}

func diagnostic(text string) string {
	const maxBytes = 4096
	if len(text) > maxBytes {
		text = text[:maxBytes] + "… (truncated)"
	}
	return display.Plain(text)
}
