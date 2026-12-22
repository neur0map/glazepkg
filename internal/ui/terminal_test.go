package ui

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"github.com/neur0map/glazepkg/internal/model"
)

func TestAsksOnTerminal(t *testing.T) {
	tests := []struct {
		src  model.Source
		args []string
		want bool
	}{
		{model.SourceAUR, []string{"yay", "-S", "--noconfirm", "x"}, true},
		{model.SourceAUR, []string{"paru", "-S", "x"}, true},
		{model.SourceAUR, []string{"sh", "-c", "makepkg -si"}, true},
		{model.SourceAUR, []string{"sudo", "-S", "pacman", "-R", "x"}, false},
		{model.SourcePacman, []string{"sudo", "-S", "pacman", "-S", "x"}, false},
		{model.SourceNpm, []string{"npm", "install", "x"}, false},
	}
	for _, tt := range tests {
		if got := asksOnTerminal(tt.src, exec.Command(tt.args[0], tt.args[1:]...)); got != tt.want {
			t.Errorf("%s %v = %v, want %v", tt.src, tt.args, got, tt.want)
		}
	}
}

func TestTerminalCmdKeepsArgsAndExitCode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("AUR is Linux only")
	}
	out, err := terminalCmd(context.Background(), []string{"printf", "%s", "a b;c"}).Output()
	if err != nil || string(out) != "a b;c" {
		t.Errorf("got %q, %v", out, err)
	}
	cmd := terminalCmd(context.Background(), []string{"sh", "-c", "exit 7"})
	cmd.Stdin = strings.NewReader("\n")
	out, err = cmd.Output()
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != 7 || !strings.Contains(string(out), "Press Enter") {
		t.Errorf("got %q, %v", out, err)
	}
}
