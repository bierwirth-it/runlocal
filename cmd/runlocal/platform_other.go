//go:build !windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bierwirth-it/runlocal/internal/handler"
)

// Diese Datei erlaubt Entwicklung und Tests außerhalb von Windows.
// Gestartet wird dort nichts.

func defaultConfigPath() string {
	if p := os.Getenv("RUNLOCAL_CONFIG"); p != "" {
		return p
	}
	return "/etc/runlocal/runlocal.json"
}

func logDir() string {
	if d, err := os.UserCacheDir(); err == nil {
		return filepath.Join(d, "runlocal", "logs")
	}
	return ""
}

func showError(title, text string) { fmt.Fprintf(os.Stderr, "%s: %s\n", title, text) }

func confirm(title, text string) bool {
	fmt.Fprintf(os.Stderr, "%s: %s(keine Rückfrage möglich, abgebrochen)\n", title, text)
	return false
}

func attachConsole() {}

func launch(c *handler.Command) (int, error) { return 0, errNotWindows }

func displayCommandLine(c *handler.Command) string {
	q := func(s string) string {
		if s == "" || strings.ContainsAny(s, " \t\"") {
			return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
		}
		return s
	}
	line := q(c.Executable)
	if c.UseCommandLine {
		if c.CommandLine != "" {
			line += " " + c.CommandLine
		}
		return line
	}
	for _, a := range c.Args {
		line += " " + q(a)
	}
	return line
}

func sortStrings(s []string) { sort.Strings(s) }
