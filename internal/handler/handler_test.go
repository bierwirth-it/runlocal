package handler

import (
	"reflect"
	"strings"
	"testing"

	"github.com/bierwirth-it/runlocal/internal/config"
)

const testConfig = `{
  "version": 1,
  "functions": {
    "kunde-zeigen": {
      "description": "Kundenmaske anzeigen",
      "executable": "C:\\Program Files\\ERP\\client.exe",
      "args": ["--show", "customer", "{nummer}"],
      "params": { "nummer": { "pattern": "[0-9]{1,10}", "required": true } }
    },
    "angebot-neu": {
      "description": "Neues Angebot vorbelegt öffnen (nicht gespeichert)",
      "executable": "C:\\Program Files\\ERP\\client.exe",
      "commandLine": "new offer customer={kunde} ref=\"{referenz}\"",
      "confirm": true,
      "params": {
        "kunde": { "pattern": "[0-9]{1,10}", "required": true },
        "referenz": { "pattern": "[A-Za-z0-9 ._/-]{1,40}", "default": "KI" }
      }
    },
    "optional": {
      "description": "Optionales Argument entfällt",
      "executable": "/usr/bin/true",
      "args": ["fix", "--filter={filter}", "ende"],
      "params": { "filter": { "pattern": "[a-z]+" } }
    },
    "aus": {
      "enabled": false,
      "executable": "C:\\x.exe"
    }
  }
}`

func cfg(t *testing.T) *config.Config {
	t.Helper()
	c, err := config.Parse([]byte(testConfig))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestParseURL(t *testing.T) {
	for _, tc := range []struct {
		in     string
		fn     string
		params map[string]string
	}{
		{"runlocal:kunde-zeigen?nummer=70001", "kunde-zeigen", map[string]string{"nummer": "70001"}},
		{"runlocal://kunde-zeigen/?nummer=70001", "kunde-zeigen", map[string]string{"nummer": "70001"}},
		{"RUNLOCAL://Kunde-Zeigen?nummer=1#frag", "kunde-zeigen", map[string]string{"nummer": "1"}},
		{"runlocal:angebot-neu?kunde=5&referenz=Anfrage%2012", "angebot-neu", map[string]string{"kunde": "5", "referenz": "Anfrage 12"}},
		{"runlocal:x", "x", map[string]string{}},
	} {
		r, err := ParseURL(tc.in)
		if err != nil {
			t.Fatalf("%s: %v", tc.in, err)
		}
		if r.Function != tc.fn || !reflect.DeepEqual(r.Params, tc.params) {
			t.Errorf("%s: got %q %v", tc.in, r.Function, r.Params)
		}
	}
	for _, bad := range []string{
		"http://kunde-zeigen", "runlocal:", "runlocal:../x", "runlocal:a b",
		"runlocal:a?x=1&x=2", "runlocal:a%2F..", "runlocal:" + strings.Repeat("a", 5000),
	} {
		if _, err := ParseURL(bad); err == nil {
			t.Errorf("%q: Fehler erwartet", bad)
		}
	}
}

func resolve(t *testing.T, u string) (*Command, error) {
	t.Helper()
	r, err := ParseURL(u)
	if err != nil {
		t.Fatal(err)
	}
	return Resolve(cfg(t), r)
}

func TestResolveArgs(t *testing.T) {
	c, err := resolve(t, "runlocal:kunde-zeigen?nummer=70001")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"--show", "customer", "70001"}; !reflect.DeepEqual(c.Args, want) || c.UseCommandLine {
		t.Errorf("got %v", c.Args)
	}
}

func TestResolveCommandLine(t *testing.T) {
	c, err := resolve(t, "runlocal:angebot-neu?kunde=42")
	if err != nil {
		t.Fatal(err)
	}
	if !c.UseCommandLine || c.CommandLine != `new offer customer=42 ref="KI"` || !c.Confirm {
		t.Errorf("got %+v", c)
	}
}

func TestOptionalArgDropped(t *testing.T) {
	c, err := resolve(t, "runlocal:optional")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"fix", "ende"}; !reflect.DeepEqual(c.Args, want) {
		t.Errorf("got %v", c.Args)
	}
	c, err = resolve(t, "runlocal:optional?filter=abc")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"fix", "--filter=abc", "ende"}; !reflect.DeepEqual(c.Args, want) {
		t.Errorf("got %v", c.Args)
	}
}

func TestResolveRejects(t *testing.T) {
	for _, u := range []string{
		"runlocal:unbekannt",    // nicht freigegeben
		"runlocal:aus",          // deaktiviert
		"runlocal:kunde-zeigen", // Pflichtparameter fehlt
		"runlocal:kunde-zeigen?nummer=70001&befehl=loeschen", // unbekannter Parameter
		"runlocal:kunde-zeigen?nummer=7%20loeschen",          // Muster verletzt
		"runlocal:kunde-zeigen?nummer=1%0A2",                 // Steuerzeichen
		"runlocal:angebot-neu?kunde=1&referenz=a%22%20b",     // Anführungszeichen
		"runlocal:kunde-zeigen?nummer=12345678901",           // zu lang fürs Muster
	} {
		if _, err := resolve(t, u); err == nil {
			t.Errorf("%s: Fehler erwartet", u)
		}
	}
}
