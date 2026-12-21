package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestExampleConfigsAreValid(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..")
	files, _ := filepath.Glob(filepath.Join(root, "examples", "*.json"))
	files = append(files, filepath.Join(root, "installer", "runlocal.json"))
	for _, f := range files {
		if _, err := Load(f); err != nil {
			t.Errorf("%v", err)
		}
	}
	if len(files) < 2 {
		t.Fatal("keine Beispielkonfigurationen gefunden")
	}
}

func TestInvalidConfigs(t *testing.T) {
	base := func(fn string) string {
		return `{"version":1,"functions":{` + fn + `}}`
	}
	for name, src := range map[string]string{
		"version":          `{"version":2,"functions":{"a":{"executable":"C:\\a.exe"}}}`,
		"leer":             `{"version":1,"functions":{}}`,
		"unbekanntes Feld": base(`"a":{"executable":"C:\\a.exe","shell":true}`),
		"relativ":          base(`"a":{"executable":"a.exe"}`),
		"Großbuchstaben":   base(`"A":{"executable":"C:\\a.exe"}`),
		"Platzhalter":      base(`"a":{"executable":"C:\\a.exe","args":["{x}"]}`),
		"unbenutzt":        base(`"a":{"executable":"C:\\a.exe","params":{"x":{"pattern":"1"}}}`),
		"ohne pattern":     base(`"a":{"executable":"C:\\a.exe","args":["{x}"],"params":{"x":{}}}`),
		"beides":           base(`"a":{"executable":"C:\\a.exe","args":["1"],"commandLine":"2"}`),
		"Klammer":          base(`"a":{"executable":"C:\\a.exe","args":["{ x"]}`),
		"log retention":    `{"version":1,"log":{"retentionDays":400},"functions":{"a":{"executable":"C:\\a.exe"}}}`,
		"log size":         `{"version":1,"log":{"maxFileSizeKB":5},"functions":{"a":{"executable":"C:\\a.exe"}}}`,
		"default":          base(`"a":{"executable":"C:\\a.exe","args":["{x}"],"params":{"x":{"pattern":"[0-9]","default":"ab"}}}`),
	} {
		if _, err := Parse([]byte(src)); err == nil {
			t.Errorf("%s: Fehler erwartet", name)
		}
	}
}

func TestBOMAndExpand(t *testing.T) {
	src := "\xef\xbb\xbf" + `{"version":1,"functions":{"a":{"executable":"\\\\srv\\share\\a.exe","args":["{{lit}}-{x}"],"params":{"x":{"pattern":"[0-9]+"}}}}}`
	c, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if got := Expand(c.Functions["a"].Args[0], map[string]string{"x": "7"}); got != "{lit}-7" {
		t.Errorf("got %q", got)
	}
	if !c.Functions["a"].Params["x"].Match("123") || c.Functions["a"].Params["x"].Match("1a") {
		t.Error("Muster nicht verankert")
	}
}

func TestLoadMissing(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "fehlt.json"))
	if err == nil || !strings.Contains(err.Error(), "fehlt.json") && !os.IsNotExist(err) {
		t.Errorf("got %v", err)
	}
}
