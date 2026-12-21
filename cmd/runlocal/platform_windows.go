//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"syscall"
	"unsafe"

	"github.com/bierwirth-it/runlocal/internal/handler"
)

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	kernel32       = syscall.NewLazyDLL("kernel32.dll")
	procMessageBox = user32.NewProc("MessageBoxW")
	procAttach     = kernel32.NewProc("AttachConsole")
)

const (
	mbOK            = 0x00000000
	mbYesNo         = 0x00000004
	mbIconError     = 0x00000010
	mbIconQuestion  = 0x00000020
	mbDefButton2    = 0x00000100
	mbSetForeground = 0x00010000
	mbTopMost       = 0x00040000
	idYes           = 6
	attachParent    = ^uintptr(0) // ATTACH_PARENT_PROCESS
)

func defaultConfigPath() string {
	base := os.Getenv("ProgramData")
	if base == "" {
		base = `C:\ProgramData`
	}
	return filepath.Join(base, "RunLocal", "runlocal.json")
}

func logDir() string {
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		return filepath.Join(d, "RunLocal", "logs")
	}
	return ""
}

func messageBox(title, text string, flags uintptr) int {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	r, _, _ := procMessageBox.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), flags|mbSetForeground|mbTopMost)
	return int(r)
}

func showError(title, text string) { messageBox(title, text, mbOK|mbIconError) }

func confirm(title, text string) bool {
	return messageBox(title, text, mbYesNo|mbIconQuestion|mbDefButton2) == idYes
}

// attachConsole verbindet die GUI-Anwendung mit der Konsole des Aufrufers,
// damit check/test/version eine Ausgabe in cmd oder PowerShell haben.
func attachConsole() {
	if h := os.Stdout.Fd(); h != 0 && h != uintptr(syscall.InvalidHandle) {
		return // Ausgabe ist umgeleitet (Datei, Pipe) oder Konsolenvariante
	}
	if r, _, _ := procAttach.Call(attachParent); r == 0 {
		return
	}
	if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
		os.Stdout = f
		os.Stderr = f
	}
}

// launch startet das Programm ohne Shell und wartet nicht auf das Ende.
func launch(c *handler.Command) (int, error) {
	cmd := exec.Command(c.Executable, c.Args...)
	if c.UseCommandLine {
		cmd = exec.Command(c.Executable)
		cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: displayCommandLine(c)}
	}
	cmd.Dir = c.WorkingDir
	if cmd.Dir == "" {
		cmd.Dir = filepath.Dir(c.Executable)
	}
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	pid := cmd.Process.Pid
	_ = cmd.Process.Release()
	return pid, nil
}

// displayCommandLine liefert die Befehlszeile, wie Windows sie erhält.
func displayCommandLine(c *handler.Command) string {
	line := syscall.EscapeArg(c.Executable)
	if c.UseCommandLine {
		if c.CommandLine != "" {
			line += " " + c.CommandLine
		}
		return line
	}
	for _, a := range c.Args {
		line += " " + syscall.EscapeArg(a)
	}
	return line
}

func sortStrings(s []string) { sort.Strings(s) }
