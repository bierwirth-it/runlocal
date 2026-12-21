// RunLocal: Handler für runlocal:-Links.
//
// Aufruf durch Windows (Registrierung als URL-Protokoll):
//
//	runlocal.exe "runlocal:funktion?param=wert"
//
// Aufrufe für Administratoren (Ausgabe in der Konsole):
//
//	runlocal.exe check [konfig.json]          Konfiguration prüfen, Funktionen auflisten
//	runlocal.exe test <link> [konfig.json]    Link auflösen, ohne etwas zu starten
//	runlocal.exe version
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bierwirth-it/runlocal/internal/config"
	"github.com/bierwirth-it/runlocal/internal/handler"
)

// version wird beim Build per -ldflags gesetzt.
var version = "dev"

const appName = "RunLocal"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		attachConsole()
		usage()
		return 2
	}
	switch strings.ToLower(args[0]) {
	case "check", "--check":
		attachConsole()
		return cmdCheck(args[1:])
	case "test", "--test":
		attachConsole()
		return cmdTest(args[1:])
	case "version", "--version", "-v":
		attachConsole()
		fmt.Println(appName, version)
		return 0
	case "help", "--help", "-h", "/?":
		attachConsole()
		usage()
		return 0
	}
	return cmdHandle(args[0])
}

func usage() {
	fmt.Printf(`%s %s - Handler für runlocal:-Links

  runlocal.exe "runlocal:funktion?param=wert"   Link ausführen (Aufruf durch Windows)
  runlocal.exe check [konfig.json]              Konfiguration prüfen
  runlocal.exe test <link> [konfig.json]        Link auflösen, ohne zu starten
  runlocal.exe version

Konfiguration: %s
`, appName, version, defaultConfigPath())
}

// cmdHandle ist der Weg für Klicks auf Links. Die Konfiguration kommt
// immer vom festen, nur für Administratoren beschreibbaren Pfad.
func cmdHandle(link string) int {
	cfg, err := config.Load(defaultConfigPath())
	if err != nil {
		fail(link, fmt.Errorf("Konfiguration nicht lesbar: %w", err))
		return 1
	}
	req, err := handler.ParseURL(link)
	if err != nil {
		fail(link, err)
		return 1
	}
	cmd, err := handler.Resolve(cfg, req)
	if err != nil {
		fail(link, err)
		return 1
	}
	if cmd.Confirm && !confirm(appName, "Soll folgende Aktion ausgeführt werden?\n\n"+cmd.Describe()) {
		logLine("abgebrochen", link, nil)
		return 0
	}
	if _, err := os.Stat(cmd.Executable); err != nil {
		fail(link, fmt.Errorf("Programm nicht gefunden: %s", cmd.Executable))
		return 1
	}
	if err := launch(cmd); err != nil {
		fail(link, fmt.Errorf("Start fehlgeschlagen: %w", err))
		return 1
	}
	logLine("gestartet", link, nil)
	return 0
}

func cmdCheck(args []string) int {
	path := defaultConfigPath()
	if len(args) > 0 {
		path = args[0]
	}
	cfg, err := config.Load(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "FEHLER:", err)
		return 1
	}
	fmt.Printf("OK: %s\n\n", path)
	for _, name := range cfg.Names() {
		f := cfg.Functions[name]
		state := ""
		if !f.IsEnabled() {
			state = " (deaktiviert)"
		}
		fmt.Printf("%s%s\n  %s\n  Programm: %s\n", name, state, f.Description, f.Executable)
		for _, p := range sortedParams(f) {
			fmt.Printf("  - %s\n", p)
		}
		if _, err := os.Stat(f.Executable); err != nil {
			fmt.Printf("  WARNUNG: Programm auf diesem Rechner nicht gefunden\n")
		}
		fmt.Println()
	}
	return 0
}

func sortedParams(f *config.Function) []string {
	var out []string
	for name, p := range f.Params {
		kind := "optional"
		if p.Required {
			kind = "Pflicht"
		} else if p.Default != "" {
			kind = "optional, Standard " + p.Default
		}
		out = append(out, fmt.Sprintf("%s (%s, Muster %s)", name, kind, p.Pattern))
	}
	sortStrings(out)
	return out
}

func cmdTest(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Aufruf: runlocal.exe test <link> [konfig.json]")
		return 2
	}
	path := defaultConfigPath()
	if len(args) > 1 {
		path = args[1]
	}
	cfg, err := config.Load(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "FEHLER:", err)
		return 1
	}
	req, err := handler.ParseURL(args[0])
	if err == nil {
		var cmd *handler.Command
		cmd, err = handler.Resolve(cfg, req)
		if err == nil {
			fmt.Print(cmd.Describe())
			fmt.Printf("Programm: %s\n", cmd.Executable)
			if cmd.UseCommandLine {
				fmt.Printf("Argumentzeile: %s\n", cmd.CommandLine)
			} else {
				fmt.Printf("Argumente: %q\n", cmd.Args)
			}
			fmt.Printf("Aufruf: %s\n", displayCommandLine(cmd))
			if cmd.Confirm {
				fmt.Println("Rückfrage beim Benutzer: ja")
			}
			return 0
		}
	}
	fmt.Fprintln(os.Stderr, "ABGELEHNT:", err)
	return 1
}

func fail(link string, err error) {
	logLine("abgelehnt", link, err)
	showError(appName, fmt.Sprintf("Der Link konnte nicht ausgeführt werden.\n\n%v\n\nLink: %s", err, truncate(link, 300)))
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// logLine schreibt ins Benutzerprotokoll; Fehler beim Protokollieren
// werden ignoriert, damit sie den Aufruf nicht verhindern.
func logLine(status, link string, err error) {
	dir := logDir()
	if dir == "" {
		return
	}
	_ = os.MkdirAll(dir, 0o755)
	path := filepath.Join(dir, "runlocal.log")
	if st, e := os.Stat(path); e == nil && st.Size() > 1<<20 {
		_ = os.Rename(path, path+".1")
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if e != nil {
		return
	}
	defer f.Close()
	msg := ""
	if err != nil {
		msg = " | " + strings.ReplaceAll(err.Error(), "\n", "; ")
	}
	fmt.Fprintf(f, "%s | %s | %s%s\n", time.Now().Format(time.RFC3339), status, truncate(link, 1000), msg)
}

var errNotWindows = errors.New("Starten ist nur unter Windows möglich")
