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
//	runlocal.exe log [anzahl]                 letzte Protokolleinträge
//	runlocal.exe version
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/bierwirth-it/runlocal/internal/config"
	"github.com/bierwirth-it/runlocal/internal/handler"
	"github.com/bierwirth-it/runlocal/internal/logfile"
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
	case "log", "--log":
		attachConsole()
		return cmdLog(args[1:])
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
  runlocal.exe log [anzahl]                     Protokollordner und letzte Einträge
  runlocal.exe version

Konfiguration: %s
Protokoll:     %s
`, appName, version, defaultConfigPath(), logDir())
}

// cmdHandle ist der Weg für Klicks auf Links. Die Konfiguration kommt
// immer vom festen, nur für Administratoren beschreibbaren Pfad.
func cmdHandle(link string) int {
	log := &logfile.Logger{Dir: logDir()}
	cfg, err := config.Load(defaultConfigPath())
	if err != nil {
		fail(log, logfile.Entry{Status: "fehler", Link: link, Err: fmt.Errorf("Konfiguration nicht lesbar: %w", err)})
		return 1
	}
	if cfg.Log != nil {
		log.RetentionDays = cfg.Log.RetentionDays
		log.MaxBytes = int64(cfg.Log.MaxFileSizeKB) * 1024
	}
	req, err := handler.ParseURL(link)
	if err != nil {
		fail(log, logfile.Entry{Status: "abgelehnt", Link: link, Err: err})
		return 1
	}
	cmd, err := handler.Resolve(cfg, req)
	if err != nil {
		fail(log, logfile.Entry{Status: "abgelehnt", Function: req.Function, Link: link, Err: err})
		return 1
	}
	entry := logfile.Entry{Function: cmd.Function, Link: link, Command: displayCommandLine(cmd)}
	if cmd.Confirm && !confirm(appName, "Soll folgende Aktion ausgeführt werden?\n\n"+cmd.Describe()) {
		entry.Status = "abgebrochen"
		_ = log.Write(entry)
		return 0
	}
	if _, err := os.Stat(cmd.Executable); err != nil {
		entry.Status, entry.Err = "fehler", fmt.Errorf("Programm nicht gefunden: %s", cmd.Executable)
		fail(log, entry)
		return 1
	}
	pid, err := launch(cmd)
	if err != nil {
		entry.Status, entry.Err = "fehler", fmt.Errorf("Start fehlgeschlagen: %w", err)
		fail(log, entry)
		return 1
	}
	entry.Status, entry.PID = "gestartet", pid
	_ = log.Write(entry)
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

func fail(log *logfile.Logger, e logfile.Entry) {
	_ = log.Write(e)
	showError(appName, fmt.Sprintf("Der Link konnte nicht ausgeführt werden.\n\n%v\n\nLink: %s\n\nProtokoll: %s", e.Err, truncate(e.Link, 300), log.Dir))
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// cmdLog zeigt Protokollordner und die letzten Einträge.
func cmdLog(args []string) int {
	n := 20
	if len(args) > 0 {
		if v, err := strconv.Atoi(args[0]); err == nil && v > 0 {
			n = v
		}
	}
	log := &logfile.Logger{Dir: logDir()}
	fmt.Printf("Protokollordner: %s\n", log.Dir)
	files := log.Files()
	if len(files) == 0 {
		fmt.Println("Keine Protokolle vorhanden.")
		return 0
	}
	var lines []string
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		fl := strings.Split(strings.TrimRight(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n"), "\n")
		lines = append(fl, lines...)
		if len(lines) >= n {
			break
		}
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	fmt.Printf("Letzte %d Einträge:\n\n", len(lines))
	for _, l := range lines {
		fmt.Println(l)
	}
	return 0
}

var errNotWindows = errors.New("Starten ist nur unter Windows möglich")
