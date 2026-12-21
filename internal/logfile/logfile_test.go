package logfile

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixed(t time.Time) func() time.Time { return func() time.Time { return t } }

func TestWriteDailyFile(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 21, 13, 5, 0, 0, time.Local)
	l := &Logger{Dir: dir, Now: fixed(now)}
	if err := l.Write(Entry{Status: "gestartet", Function: "kunde-zeigen", PID: 42, Command: `C:\x.exe "a"`, Link: "runlocal:kunde-zeigen?nummer=1"}); err != nil {
		t.Fatal(err)
	}
	if err := l.Write(Entry{Status: "abgelehnt", Link: "runlocal:x\nfalsch", Err: errors.New("Funktion \"x\" ist nicht freigegeben")}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "runlocal-2026-12-21.log"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\r\n")
	if len(lines) != 2 {
		t.Fatalf("2 Zeilen erwartet: %q", data)
	}
	if lines[0] != `2026-12-21 13:05:00 | gestartet | Funktion=kunde-zeigen | PID=42 | Aufruf=C:\x.exe "a" | Link=runlocal:kunde-zeigen?nummer=1` {
		t.Errorf("Zeile 1: %s", lines[0])
	}
	if !strings.Contains(lines[1], "abgelehnt | Fehler=Funktion") || !strings.Contains(lines[1], "Link=runlocal:x falsch") {
		t.Errorf("Zeile 2: %s", lines[1])
	}
}

func TestSizeLimitRotates(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 21, 8, 0, 0, 0, time.Local)
	l := &Logger{Dir: dir, MaxBytes: 300, Now: fixed(now)}
	for i := 0; i < 20; i++ {
		_ = l.Write(Entry{Status: "gestartet", Link: strings.Repeat("x", 60)})
	}
	cur, _ := os.Stat(filepath.Join(dir, "runlocal-2026-12-21.log"))
	old, err := os.Stat(filepath.Join(dir, "runlocal-2026-12-21.1.log"))
	if err != nil || cur == nil {
		t.Fatalf("Rotation erwartet: %v", err)
	}
	if cur.Size() > 300 || old.Size() > 300 {
		t.Errorf("Größen %d / %d über Limit", cur.Size(), old.Size())
	}
	if n := len(l.Files()); n != 2 {
		t.Errorf("2 Dateien erwartet, %d", n)
	}
}

func TestRetention(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{
		"runlocal-2026-12-14.log", // 8 Tage alt -> weg
		"runlocal-2026-12-14.1.log",
		"runlocal-2026-12-15.log", // 7. Tag -> bleibt
		"runlocal-2026-12-20.log",
		"runlocal.log", "runlocal.log.1", // altes Format -> weg
		"andere-datei.txt", // fremd -> bleibt
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	l := &Logger{Dir: dir, RetentionDays: 7, Now: fixed(time.Date(2026, 12, 21, 0, 30, 0, 0, time.Local))}
	_ = l.Write(Entry{Status: "gestartet"})
	var got []string
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		got = append(got, e.Name())
	}
	want := "andere-datei.txt runlocal-2026-12-15.log runlocal-2026-12-20.log runlocal-2026-12-21.log"
	if strings.Join(got, " ") != want {
		t.Errorf("got %v", got)
	}
}
