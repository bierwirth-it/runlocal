// Package handler übersetzt einen runlocal:-Link in einen Programmaufruf.
//
// Ablauf: Link zerlegen, Funktion in der Konfiguration suchen, jeden
// Parameter gegen sein Muster prüfen, feste Argumente mit den Werten
// füllen. Das Ergebnis ist ein Command, das ohne Shell gestartet wird.
package handler

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/bierwirth-it/runlocal/internal/config"
)

// Scheme ist das registrierte URL-Schema.
const Scheme = "runlocal"

// MaxURLLength begrenzt die Länge eines Links.
const MaxURLLength = 4096

var funcNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

// Request ist ein zerlegter Link.
type Request struct {
	Function string
	Params   map[string]string
}

// Command ist der fertige, geprüfte Programmaufruf.
type Command struct {
	Function    string
	Description string
	Executable  string
	// Args ist gesetzt, wenn die Funktion args verwendet.
	Args []string
	// CommandLine ist gesetzt, wenn die Funktion commandLine verwendet.
	CommandLine string
	// UseCommandLine unterscheidet die beiden Varianten.
	UseCommandLine bool
	WorkingDir     string
	Confirm        bool
	Params         map[string]string
}

// ParseURL zerlegt runlocal:funktion?a=1&b=2 bzw. runlocal://funktion/?a=1.
func ParseURL(raw string) (*Request, error) {
	if len(raw) > MaxURLLength {
		return nil, fmt.Errorf("Link ist länger als %d Zeichen", MaxURLLength)
	}
	raw = strings.TrimSpace(raw)
	prefix := Scheme + ":"
	if len(raw) < len(prefix) || !strings.EqualFold(raw[:len(prefix)], prefix) {
		return nil, fmt.Errorf("Link beginnt nicht mit %s", prefix)
	}
	rest := strings.TrimPrefix(raw[len(prefix):], "//")
	query := ""
	if i := strings.IndexAny(rest, "?#"); i >= 0 {
		if rest[i] == '?' {
			query = rest[i+1:]
			if j := strings.IndexByte(query, '#'); j >= 0 {
				query = query[:j]
			}
		}
		rest = rest[:i]
	}
	rest = strings.TrimSuffix(rest, "/")
	name, err := url.PathUnescape(rest)
	if err != nil {
		return nil, fmt.Errorf("Funktionsname ungültig kodiert: %w", err)
	}
	name = strings.ToLower(name)
	if !funcNameRe.MatchString(name) {
		return nil, fmt.Errorf("Funktionsname %q ungültig", name)
	}
	values, err := url.ParseQuery(query)
	if err != nil {
		return nil, fmt.Errorf("Parameter ungültig kodiert: %w", err)
	}
	params := make(map[string]string, len(values))
	for k, v := range values {
		if len(v) != 1 {
			return nil, fmt.Errorf("Parameter %q ist mehrfach angegeben", k)
		}
		params[k] = v[0]
	}
	return &Request{Function: name, Params: params}, nil
}

// Resolve prüft einen Request gegen die Konfiguration und baut den Aufruf.
func Resolve(cfg *config.Config, req *Request) (*Command, error) {
	fn, ok := cfg.Functions[req.Function]
	if !ok {
		return nil, fmt.Errorf("Funktion %q ist nicht freigegeben", req.Function)
	}
	if !fn.IsEnabled() {
		return nil, fmt.Errorf("Funktion %q ist deaktiviert", req.Function)
	}

	values := map[string]string{}
	var errs []error
	for _, k := range sortedKeys(req.Params) {
		if _, ok := fn.Params[k]; !ok {
			errs = append(errs, fmt.Errorf("Parameter %q ist für %q nicht erlaubt", k, req.Function))
		}
	}
	for _, k := range sortedKeys(fn.Params) {
		p := fn.Params[k]
		v, given := req.Params[k]
		if !given || v == "" {
			if p.Required {
				errs = append(errs, fmt.Errorf("Parameter %q fehlt", k))
				continue
			}
			values[k] = p.Default
			continue
		}
		if len(v) > p.Limit() {
			errs = append(errs, fmt.Errorf("Parameter %q ist länger als %d Zeichen", k, p.Limit()))
			continue
		}
		if bad := forbiddenRune(v); bad != "" {
			errs = append(errs, fmt.Errorf("Parameter %q enthält ein unzulässiges Zeichen (%s)", k, bad))
			continue
		}
		if !p.Match(v) {
			errs = append(errs, fmt.Errorf("Parameter %q hat einen unzulässigen Wert", k))
			continue
		}
		values[k] = v
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	cmd := &Command{
		Function:    req.Function,
		Description: fn.Description,
		Executable:  fn.Executable,
		WorkingDir:  config.Expand(fn.WorkingDir, values),
		Confirm:     fn.Confirm,
		Params:      values,
	}
	if fn.CommandLine != "" {
		cmd.UseCommandLine = true
		cmd.CommandLine = config.Expand(fn.CommandLine, values)
		return cmd, nil
	}
	for _, a := range fn.Args {
		skip := false
		for _, ph := range config.Placeholders(a) {
			if values[ph] == "" {
				skip = true
				break
			}
		}
		if skip {
			continue
		}
		cmd.Args = append(cmd.Args, config.Expand(a, values))
	}
	return cmd, nil
}

// forbiddenRune lehnt Zeichen ab, die unabhängig vom Muster nie in einen
// Programmaufruf gehören: Steuerzeichen und doppelte Anführungszeichen.
func forbiddenRune(v string) string {
	for _, r := range v {
		switch {
		case r == '"':
			return `"`
		case unicode.IsControl(r):
			return fmt.Sprintf("U+%04X", r)
		}
	}
	return ""
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Describe liefert eine lesbare Beschreibung des Aufrufs.
func (c *Command) Describe() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Funktion: %s\n", c.Function)
	if c.Description != "" {
		fmt.Fprintf(&b, "Beschreibung: %s\n", c.Description)
	}
	for _, k := range sortedKeys(c.Params) {
		if c.Params[k] != "" {
			fmt.Fprintf(&b, "  %s = %s\n", k, c.Params[k])
		}
	}
	return b.String()
}
