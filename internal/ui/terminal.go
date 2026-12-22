package ui

import (
	"context"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/neur0map/glazepkg/internal/model"
)

// asksOnTerminal reports whether cmd builds from the AUR. yay, paru and makepkg
// call sudo themselves, on the terminal, so the modal's password field cannot
// answer them and a captured run waits forever (#76).
func asksOnTerminal(src model.Source, cmd *exec.Cmd) bool {
	if src != model.SourceAUR || len(cmd.Args) == 0 {
		return false
	}
	switch cmd.Args[0] {
	case "yay", "paru", "sh":
		return true
	}
	return false
}

// terminalCmd runs args and, when they fail, keeps the output on screen until
// Enter: gpk redraws over it as soon as the command returns.
func terminalCmd(ctx context.Context, args []string) *exec.Cmd {
	const script = `"$@"; s=$?; [ $s = 0 ] || { printf '\nFailed (exit %s). Press Enter to go back to gpk. ' $s; read -r _; }; exit $s`
	return exec.CommandContext(ctx, "sh", append([]string{"-c", script, "sh"}, args...)...)
}

// runOnTerminal hands the terminal to cmd and takes it back when it ends.
// Bubble Tea turns the mouse off for cmd and leaves it off, so ask for it again.
func (m *Model) runOnTerminal(ctx context.Context, cmd *exec.Cmd, done func(error) tea.Msg) tea.Cmd {
	c := terminalCmd(ctx, cmd.Args)
	c.Dir, c.Env = cmd.Dir, cmd.Env
	run := tea.ExecProcess(c, done)
	if mouse := m.enableMouse(); mouse != nil {
		return tea.Sequence(run, mouse)
	}
	return run
}
