// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package restoredrill

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"gorm.io/gorm"
)

// Exit codes of `openrisk restore-check`.
const (
	ExitOK          = 0
	ExitCheckFailed = 1
	ExitError       = 2
)

// RunCLI is `openrisk restore-check --counts FILE --uploads DIR --report FILE`.
// A report of "-" goes to stdout, where the drill script collects it; every
// message goes to stderr. connect opens the database named by the
// environment; it is a parameter so the command can be tested without one.
func RunCLI(ctx context.Context, args []string, stdout, stderr io.Writer, connect func() (*gorm.DB, error)) int {
	fs := flag.NewFlagSet("restore-check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	countsPath := fs.String("counts", "", "row-counts.tsv recorded with the backup")
	uploads := fs.String("uploads", "/app/uploads", "restored uploads directory")
	reportPath := fs.String("report", "", "where to write the checks section (Markdown), - for stdout")
	if err := fs.Parse(args); err != nil {
		return ExitError
	}
	if *countsPath == "" || *reportPath == "" {
		fmt.Fprintln(stderr, "restore-check: --counts and --report are required")
		return ExitError
	}

	f, err := os.Open(*countsPath)
	if err != nil {
		fmt.Fprintf(stderr, "restore-check: %v\n", err)
		return ExitError
	}
	expected, err := ReadCounts(f)
	f.Close()
	if err != nil {
		fmt.Fprintf(stderr, "restore-check: %v\n", err)
		return ExitError
	}
	if len(expected) == 0 {
		fmt.Fprintln(stderr, "restore-check: the row counts list no table; nothing to compare")
		return ExitError
	}

	db, err := connect()
	if err != nil {
		fmt.Fprintf(stderr, "restore-check: %v\n", err)
		return ExitError
	}
	res, runErr := Run(ctx, Config{DB: db, Expected: expected, UploadsDir: *uploads})

	report := ""
	if res != nil {
		report = Markdown(res)
	}
	if runErr != nil {
		report += "\n**The checks could not finish:** " + runErr.Error() + "\n"
	}
	if *reportPath == "-" {
		if _, err := io.WriteString(stdout, report); err != nil {
			fmt.Fprintf(stderr, "restore-check: writing the report: %v\n", err)
			return ExitError
		}
	} else if err := os.WriteFile(*reportPath, []byte(report), 0o600); err != nil {
		fmt.Fprintf(stderr, "restore-check: writing %s: %v\n", *reportPath, err)
		return ExitError
	}
	switch {
	case runErr != nil:
		fmt.Fprintf(stderr, "restore-check: %v\n", runErr)
		return ExitError
	case !res.OK():
		fmt.Fprintf(stderr, "restore-check: the %s check failed\n", res.Failed)
		return ExitCheckFailed
	}
	return ExitOK
}
