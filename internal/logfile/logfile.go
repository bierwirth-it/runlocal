// Package logfile schreibt das Protokoll von RunLocal.
//
// Pro Tag eine Datei runlocal-JJJJ-MM-TT.log. Überschreitet die Datei die
// Maximalgröße, wird sie in runlocal-JJJJ-MM-TT.1.log umbenannt (eine
// ältere .1-Datei desselben Tages wird ersetzt) und neu begonnen. Dateien,
// die älter als die Aufbewahrungsdauer sind, werden bei jedem Aufruf
// gelöscht. Der Platzbedarf ist damit höchstens
// Aufbewahrungstage × 2 × Maximalgröße.
package logfile

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	DefaultRetentionDays = 7
	DefaultMaxBytes      = 1 << 20 // 1 MB
	prefix               = "runlocal-"
)

var nameRe = regexp.MustCompile(`^runlocal-(\d{4}-\d{2}-\d{2})(\.1)?\.log$`)

// Logger schreibt Einträge in Tagesdateien.
type Logger struct {
	Dir           string
	RetentionDays int
	MaxBytes      int64
	Now           func() time.Time
}

// Entry ist ein Protokolleintrag.
type Entry struct {
	Status   string // gestartet, abgelehnt, abgebrochen, fehler
	Function string
	Link     string
	Command  string
	PID      int
	Err      error
}

func (l *Logger) now() time.Time {
	if l.Now != nil {
		return l.Now()
	}
	return time.Now()
}

func (l *Logger) retention() int {
	if l.RetentionDays > 0 {
		return l.RetentionDays
	}
	return DefaultRetentionDays
}

func (l *Logger) maxBytes() int64 {
	if l.MaxBytes > 0 {
		return l.MaxBytes
	}
	return DefaultMaxBytes
}

// FileFor liefert die Protokolldatei eines Tages.
func (l *Logger) FileFor(t time.Time) string {
	return filepath.Join(l.Dir, prefix+t.Format("2006-01-02")+".log")
}

// Write schreibt einen Eintrag. Fehler beim Protokollieren werden
// zurückgegeben, sollen den Aufruf aber nicht verhindern.
func (l *Logger) Write(e Entry) error {
	if l.Dir == "" {
		return nil
	}
	if err := os.MkdirAll(l.Dir, 0o755); err != nil {
		return err
	}
	now := l.now()
	l.Cleanup()
	line := format(now, e)
	path := l.FileFor(now)
	if st, err := os.Stat(path); err == nil && st.Size()+int64(len(line)) > l.maxBytes() {
		_ = os.Rename(path, strings.TrimSuffix(path, ".log")+".1.log")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(line)
	return err
}

// Cleanup löscht Protokolle, die älter als die Aufbewahrungsdauer sind,
// sowie Dateien im alten Format (runlocal.log, runlocal.log.1).
func (l *Logger) Cleanup() {
	entries, err := os.ReadDir(l.Dir)
	if err != nil {
		return
	}
	now := l.now()
	oldest := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).
		AddDate(0, 0, -(l.retention() - 1))
	for _, de := range entries {
		name := de.Name()
		if name == "runlocal.log" || name == "runlocal.log.1" {
			_ = os.Remove(filepath.Join(l.Dir, name))
			continue
		}
		m := nameRe.FindStringSubmatch(name)
		if m == nil {
			continue
		}
		day, err := time.ParseInLocation("2006-01-02", m[1], now.Location())
		if err != nil {
			continue
		}
		if day.Before(oldest) {
			_ = os.Remove(filepath.Join(l.Dir, name))
		}
	}
}

// Files liefert die vorhandenen Protokolldateien, neueste zuerst.
func (l *Logger) Files() []string {
	entries, err := os.ReadDir(l.Dir)
	if err != nil {
		return nil
	}
	var out []string
	for i := len(entries) - 1; i >= 0; i-- {
		if nameRe.MatchString(entries[i].Name()) {
			out = append(out, filepath.Join(l.Dir, entries[i].Name()))
		}
	}
	return out
}

func format(t time.Time, e Entry) string {
	parts := []string{t.Format("2006-01-02 15:04:05"), e.Status}
	if e.Function != "" {
		parts = append(parts, "Funktion="+e.Function)
	}
	if e.PID > 0 {
		parts = append(parts, fmt.Sprintf("PID=%d", e.PID))
	}
	if e.Err != nil {
		parts = append(parts, "Fehler="+clean(e.Err.Error(), 500))
	}
	if e.Command != "" {
		parts = append(parts, "Aufruf="+clean(e.Command, 1000))
	}
	if e.Link != "" {
		parts = append(parts, "Link="+clean(e.Link, 1000))
	}
	return strings.Join(parts, " | ") + "\r\n"
}

// clean entfernt Zeilenumbrüche und Steuerzeichen, damit jeder Eintrag
// genau eine Zeile bleibt, und kürzt lange Werte.
func clean(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, s)
	if len(s) > max {
		s = s[:max] + "..."
	}
	return s
}
