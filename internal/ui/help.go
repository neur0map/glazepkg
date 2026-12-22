package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// helpBody returns the keybinds reference text shown inside the help modal.
// Pure content — caller is responsible for framing.
func helpBody() string {
	keybinds := []struct {
		key  string
		desc string
	}{
		{"↑/↓, j/k", "Move"},
		{"PgDn/PgUp", "Page down/up (Ctrl+d/u for half)"},
		{"g/G", "First/last"},
		{"Tab/Shift+Tab", "Next/previous manager"},
		{"/ or Ctrl+f", "Search what is installed"},
		{"i", "Search for something new and install it"},
		{"Enter", "Open the package"},
		{"u", "Upgrade the package"},
		{"x", "Remove the package"},
		{"U", "Upgrade everything of the open manager"},
		{"m, then space", "Mark several, for u or x"},
		{"f", "Filter by size or updates"},
		{"Esc", "Clear, close or go back"},
		{"r", "Scan again"},
		{"Q", "What is waiting to run"},
		{"s", "Save a snapshot"},
		{"d", "Changes since the last snapshot"},
		{"e", "Export the list"},
		{"t", "Theme"},
		{"", ""},
		{"On a package:", ""},
		{"d", "Dependencies"},
		{"o", "Open its page in the browser"},
		{"h", "Its --help text"},
		{"m", "Its man page"},
		{"e", "Edit the description"},
		{"", ""},
		{"Click", "Select; click again to open"},
		{"Wheel", "Scroll"},
		{"?/h", "Toggle this help"},
		{"q", "Quit"},
	}

	var b strings.Builder
	for i, kb := range keybinds {
		keyStyle := lipgloss.NewStyle().Foreground(ColorCyan).Width(18)
		descStyle := lipgloss.NewStyle().Foreground(ColorText)
		b.WriteString(keyStyle.Render(kb.key))
		b.WriteString(descStyle.Render(kb.desc))
		if i < len(keybinds)-1 {
			b.WriteString("\n")
		}
	}
	b.WriteString("\n\n")
	b.WriteString(StyleDim.Render("RU layout maps to same key positions"))
	return b.String()
}
