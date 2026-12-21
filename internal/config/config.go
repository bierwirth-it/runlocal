// Package config lädt und prüft die Funktionsliste von RunLocal.
//
// Die Konfiguration ist eine JSON-Datei. Sie legt fest, welche Funktionen
// ein runlocal:-Link aufrufen darf, welches Programm dafür gestartet wird,
// welche Argumente fest vorgegeben sind und welche Parameter der Link
// liefern darf. Alles, was nicht in der Konfiguration steht, wird abgelehnt.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// SupportedVersion ist die Version des Konfigurationsformats.
const SupportedVersion = 1

// DefaultMaxLength begrenzt die Länge eines Parameterwerts, wenn die
// Konfiguration keinen eigenen Wert setzt.
const DefaultMaxLength = 256

var (
	nameRe      = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
	paramNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)
)

// Config ist der Inhalt der Konfigurationsdatei.
type Config struct {
	Version   int                  `json:"version"`
	Log       *LogSettings         `json:"log,omitempty"`
	Functions map[string]*Function `json:"functions"`
}

// LogSettings steuert das Protokoll (optional).
type LogSettings struct {
	// RetentionDays: so viele Tage (inkl. heute) bleiben Protokolle erhalten. Standard 7.
	RetentionDays int `json:"retentionDays,omitempty"`
	// MaxFileSizeKB: Maximalgröße einer Tagesdatei in KB. Standard 1024.
	MaxFileSizeKB int `json:"maxFileSizeKB,omitempty"`
}

// Function beschreibt eine aufrufbare Funktion.
type Function struct {
	// Description erscheint in Rückfragen und Fehlermeldungen.
	Description string `json:"description"`
	// Enabled = false sperrt die Funktion, ohne sie zu löschen.
	Enabled *bool `json:"enabled,omitempty"`
	// Executable ist der absolute Pfad des zu startenden Programms.
	Executable string `json:"executable"`
	// Args ist die Argumentliste. Jedes Element darf Platzhalter {name}
	// enthalten. Ein Element, das einen leeren optionalen Parameter
	// enthält, entfällt komplett.
	Args []string `json:"args,omitempty"`
	// CommandLine ist die Alternative zu Args: eine vollständige
	// Argumentzeile (ohne Programmname), die unverändert an das Programm
	// übergeben wird. Für Programme, die eine eigene Syntax erwarten.
	CommandLine string `json:"commandLine,omitempty"`
	// WorkingDir ist das Arbeitsverzeichnis (optional).
	WorkingDir string `json:"workingDir,omitempty"`
	// Confirm = true fragt vor dem Start beim Benutzer nach.
	Confirm bool `json:"confirm,omitempty"`
	// Params beschreibt die erlaubten Parameter.
	Params map[string]*Param `json:"params,omitempty"`
}

// Param beschreibt einen erlaubten Parameter.
type Param struct {
	Description string `json:"description,omitempty"`
	// Pattern ist ein regulärer Ausdruck, der den gesamten Wert abdecken
	// muss (er wird automatisch verankert).
	Pattern   string `json:"pattern"`
	Required  bool   `json:"required,omitempty"`
	Default   string `json:"default,omitempty"`
	MaxLength int    `json:"maxLength,omitempty"`

	re *regexp.Regexp
}

// IsEnabled meldet, ob die Funktion aufgerufen werden darf.
func (f *Function) IsEnabled() bool { return f.Enabled == nil || *f.Enabled }

// Match prüft einen Wert gegen das Muster des Parameters.
func (p *Param) Match(v string) bool { return p.re != nil && p.re.MatchString(v) }

// Limit liefert die maximale Länge eines Werts.
func (p *Param) Limit() int {
	if p.MaxLength > 0 {
		return p.MaxLength
	}
	return DefaultMaxLength
}

// Load liest und prüft eine Konfigurationsdatei.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

// Parse prüft den Inhalt einer Konfigurationsdatei.
func Parse(data []byte) (*Config, error) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")) // UTF-8-BOM aus Windows-Editoren
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var cfg Config
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("JSON ungültig: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) validate() error {
	if c.Version != SupportedVersion {
		return fmt.Errorf("version %d wird nicht unterstützt (erwartet %d)", c.Version, SupportedVersion)
	}
	if c.Log != nil {
		if c.Log.RetentionDays < 0 || c.Log.RetentionDays > 365 {
			return errors.New("log.retentionDays muss zwischen 1 und 365 liegen")
		}
		if c.Log.MaxFileSizeKB < 0 || (c.Log.MaxFileSizeKB > 0 && c.Log.MaxFileSizeKB < 16) || c.Log.MaxFileSizeKB > 102400 {
			return errors.New("log.maxFileSizeKB muss zwischen 16 und 102400 liegen")
		}
	}
	if len(c.Functions) == 0 {
		return errors.New("keine Funktionen definiert")
	}
	var errs []error
	for _, name := range c.Names() {
		if err := c.Functions[name].validate(name); err != nil {
			errs = append(errs, fmt.Errorf("Funktion %q: %w", name, err))
		}
	}
	return errors.Join(errs...)
}

// Names liefert die Funktionsnamen sortiert.
func (c *Config) Names() []string {
	names := make([]string, 0, len(c.Functions))
	for n := range c.Functions {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func (f *Function) validate(name string) error {
	if !nameRe.MatchString(name) {
		return errors.New("Name nur aus a-z, 0-9, '-' und '_' (max. 64 Zeichen, Kleinbuchstaben)")
	}
	if f == nil {
		return errors.New("leer")
	}
	if f.Executable == "" {
		return errors.New("executable fehlt")
	}
	if !isAbs(f.Executable) {
		return fmt.Errorf("executable muss ein absoluter Pfad sein: %s", f.Executable)
	}
	if strings.ContainsAny(f.Executable, `"`+"\x00") {
		return errors.New("executable enthält unzulässige Zeichen")
	}
	if f.CommandLine != "" && len(f.Args) > 0 {
		return errors.New("args und commandLine schließen sich aus")
	}
	for pname, p := range f.Params {
		if !paramNameRe.MatchString(pname) {
			return fmt.Errorf("Parametername %q ungültig", pname)
		}
		if p == nil || p.Pattern == "" {
			return fmt.Errorf("Parameter %q: pattern fehlt", pname)
		}
		re, err := regexp.Compile(`^(?:` + p.Pattern + `)$`)
		if err != nil {
			return fmt.Errorf("Parameter %q: pattern ungültig: %w", pname, err)
		}
		p.re = re
		if p.Required && p.Default != "" {
			return fmt.Errorf("Parameter %q: required und default schließen sich aus", pname)
		}
		if p.Default != "" && !p.Match(p.Default) {
			return fmt.Errorf("Parameter %q: default passt nicht zum pattern", pname)
		}
	}
	used := map[string]bool{}
	templates := append([]string{f.CommandLine, f.WorkingDir}, f.Args...)
	for _, t := range templates {
		if err := checkTemplate(t); err != nil {
			return err
		}
		for _, ph := range Placeholders(t) {
			if _, ok := f.Params[ph]; !ok {
				return fmt.Errorf("Platzhalter {%s} ist nicht unter params definiert", ph)
			}
			used[ph] = true
		}
	}
	for pname := range f.Params {
		if !used[pname] {
			return fmt.Errorf("Parameter %q wird in keinem Argument verwendet", pname)
		}
	}
	return nil
}

type part struct {
	text        string
	placeholder bool
}

// parseTemplate zerlegt eine Vorlage in Text und Platzhalter {name}.
// {{ und }} stehen für eine wörtliche Klammer.
func parseTemplate(t string) ([]part, error) {
	var parts []part
	var lit strings.Builder
	for i := 0; i < len(t); i++ {
		c := t[i]
		switch {
		case c == '{' && i+1 < len(t) && t[i+1] == '{':
			lit.WriteByte('{')
			i++
		case c == '}' && i+1 < len(t) && t[i+1] == '}':
			lit.WriteByte('}')
			i++
		case c == '{':
			j := strings.IndexByte(t[i:], '}')
			if j < 0 || !paramNameRe.MatchString(t[i+1:i+j]) {
				return nil, fmt.Errorf("Vorlage %q: ungültiger Platzhalter (Platzhalter {name}, Literal {{ oder }})", t)
			}
			if lit.Len() > 0 {
				parts = append(parts, part{text: lit.String()})
				lit.Reset()
			}
			parts = append(parts, part{text: t[i+1 : i+j], placeholder: true})
			i += j
		case c == '}':
			return nil, fmt.Errorf("Vorlage %q: einzelne } (Literal als }})", t)
		default:
			lit.WriteByte(c)
		}
	}
	if lit.Len() > 0 {
		parts = append(parts, part{text: lit.String()})
	}
	return parts, nil
}

func checkTemplate(t string) error {
	_, err := parseTemplate(t)
	return err
}

// isAbs erkennt Windows-Pfade (C:\..., \\server\...) und, für Tests, Unix-Pfade.
func isAbs(p string) bool {
	if len(p) >= 3 && p[1] == ':' && (p[2] == '\\' || p[2] == '/') &&
		((p[0] >= 'A' && p[0] <= 'Z') || (p[0] >= 'a' && p[0] <= 'z')) {
		return true
	}
	if strings.HasPrefix(p, `\\`) {
		return true
	}
	return filepath.IsAbs(p)
}

// Placeholders liefert die Platzhalter einer (geprüften) Vorlage.
func Placeholders(t string) []string {
	parts, _ := parseTemplate(t)
	var out []string
	for _, p := range parts {
		if p.placeholder {
			out = append(out, p.text)
		}
	}
	return out
}

// Expand setzt Werte in eine (geprüfte) Vorlage ein. Fehlende Werte werden zu "".
func Expand(t string, values map[string]string) string {
	parts, _ := parseTemplate(t)
	var b strings.Builder
	for _, p := range parts {
		if p.placeholder {
			b.WriteString(values[p.text])
		} else {
			b.WriteString(p.text)
		}
	}
	return b.String()
}
