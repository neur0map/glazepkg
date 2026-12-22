package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/neur0map/glazepkg/internal/manager"
	"github.com/neur0map/glazepkg/internal/model"
)

// renderHeader returns the centered title block for the list view: the
// animated "GlazePKG" wordmark on its own line, followed by a dim summary
// line (manager count + pending updates) underneath. Both are centered to
// the terminal width so they group visually with the tabs and panel below.
func (m Model) renderHeader() string {
	const titleText = "GlazePKG"
	reveal := m.titleReveal
	if reveal > len(titleText) {
		reveal = len(titleText)
	}
	visible := titleText[:reveal]
	hidden := strings.Repeat(" ", len(titleText)-reveal)

	caret := ""
	if reveal < len(titleText) {
		caret = lipgloss.NewStyle().Foreground(ColorBlue).Bold(true).Render("▏")
		// Steal one space from hidden so the total width stays constant
		// during the reveal (prevents the title from "jumping" as chars
		// land). Once reveal catches up, the caret disappears.
		if len(hidden) > 0 {
			hidden = hidden[1:]
		}
	}

	titleStyle := lipgloss.NewStyle().Foreground(ColorBlue).Bold(true)
	title := titleStyle.Render(visible) + caret + titleStyle.Render(hidden)
	if m.updateBanner != "" {
		title += "  " + StyleUpdateBanner.Render(m.updateBanner)
	}
	title = lipgloss.PlaceHorizontal(m.width, lipgloss.Center, title)

	summary := lipgloss.PlaceHorizontal(m.width, lipgloss.Center, m.renderSummary())

	return title + "\n" + summary
}

// renderSummary returns a dim one-liner shown under the centered title in
// the list view: distinct active managers and count of packages with
// updates available. (Total package count is already shown in the ALL tab,
// so we don't duplicate it here.)
func (m Model) renderSummary() string {
	managersSeen := map[model.Source]bool{}
	updates := 0
	for _, p := range m.allPkgs {
		managersSeen[p.Source] = true
		if p.LatestVersion != "" && p.LatestVersion != p.Version {
			updates++
		}
	}
	dim := lipgloss.NewStyle().Foreground(ColorSubtext)
	accent := lipgloss.NewStyle().Foreground(ColorText).Bold(true)
	dot := dim.Render(" · ")

	out := accent.Render(fmt.Sprintf("%d", len(managersSeen))) + dim.Render(" managers")
	if updates > 0 {
		up := lipgloss.NewStyle().Foreground(ColorYellow).Bold(true)
		out += dot + up.Render(fmt.Sprintf("↑ %d updates", updates))
	}
	return out
}

// hint is one "key action" pair in the bar under a view.
type hint struct{ key, action string }

// keyHints returns what can be pressed right now, the most useful first. Keys
// the package or its manager can't act on are left out.
func (m Model) keyHints() []hint {
	switch m.view {
	case viewList:
		if m.filtering {
			return []hint{{"enter", "keep"}, {"esc", "clear"}}
		}
		if m.multiSelect {
			return []hint{
				{"space", "mark"}, {"u", "upgrade marked"}, {"x", "remove marked"},
				{"/", "search"}, {"esc", "done"},
			}
		}
		return []hint{
			{"/", "search"}, {"i", "install"}, {"enter", "details"}, {"u", "upgrade"},
			{"x", "remove"}, {"tab", "manager"}, {"?", "help"}, {"q", "quit"},
			{"m", "select"}, {"f", "size"}, {"U", "upgrade all"}, {"r", "rescan"},
			{"s", "snapshot"}, {"d", "diff"}, {"e", "export"}, {"t", "theme"},
		}

	case viewDetail:
		if m.editingDesc {
			return []hint{{"enter", "save"}, {"esc", "cancel"}}
		}
		var hints []hint
		if mgr := manager.BySource(m.detailPkg.Source); mgr != nil && mgr.Available() {
			if _, ok := mgr.(manager.Upgrader); ok {
				hints = append(hints, hint{"u", "upgrade"})
			}
			if _, ok := mgr.(manager.Remover); ok {
				hints = append(hints, hint{"x", "remove"})
			}
		}
		if len(m.detailPkg.DependsOn) > 0 || len(m.detailPkg.RequiredBy) > 0 {
			hints = append(hints, hint{"d", "dependencies"})
		}
		if packageURL(m.detailPkg) != "" {
			hints = append(hints, hint{"o", "open page"})
		}
		if manAvailable() {
			hints = append(hints, hint{"m", "man"})
		}
		return append(hints, hint{"h", "usage"}, hint{"e", "edit description"}, hint{"esc", "back"})

	case viewDiff:
		return []hint{{"↑/↓", "scroll"}, {"esc", "back"}}

	case viewSearch:
		if m.searchInput.Focused() {
			return []hint{{"enter", "search"}, {"esc", "back"}}
		}
		hints := []hint{{"i", "install"}}
		if g, _ := m.searchRowAt(m.searchCursor); g >= 0 && len(m.searchResults[g].entries) > 1 {
			hints = append(hints, hint{"enter", "other managers"})
		}
		return append(hints, hint{"/", "new search"}, hint{"esc", "back"})
	}
	return nil
}

// renderKeyBar draws the hints on as many lines as they need.
func (m Model) renderKeyBar(width int) string {
	keyStyle := lipgloss.NewStyle().Foreground(ColorCyan).Bold(true)
	actionStyle := lipgloss.NewStyle().Foreground(ColorText)

	line := ""
	if m.view == viewList {
		badge := lipgloss.NewStyle().Foreground(ColorYellow).Bold(true)
		if m.multiSelect {
			line = badge.Render(fmt.Sprintf("[%d selected]", m.selectionCount()))
		} else if m.sizeFilter > 0 {
			line = badge.Render("[" + sizeFilters[m.sizeFilter].Label + "]")
		}
	}
	const gap = "   "
	var lines []string
	for _, h := range m.keyHints() {
		text := keyStyle.Render(h.key) + " " + actionStyle.Render(h.action)
		switch {
		case line == "":
			line = text
		case lipgloss.Width(line)+len(gap)+lipgloss.Width(text) > width:
			lines = append(lines, line)
			line = text
		default:
			line += gap + text
		}
	}
	return strings.Join(append(lines, line), "\n")
}

// centeredFooter is the message line and key bar of the detail and install
// search views, which keep both under their panel.
func (m Model) centeredFooter() string {
	return lipgloss.PlaceHorizontal(m.width, lipgloss.Center, StyleStatusBar.Render(truncateToWidth(m.statusMsg, m.width-2))) + "\n" +
		lipgloss.PlaceHorizontal(m.width, lipgloss.Center, m.renderKeyBar(m.width-4))
}

// renderFooter is the same for the other views. A message sits on the rule, so
// the keys stay readable and nothing moves when it comes and goes.
func (m Model) renderFooter() string {
	width := footerWidth(m.width)
	rule := StyleDim.Render(strings.Repeat("─", width))
	if m.statusMsg != "" {
		msg := " " + truncateToWidth(m.statusMsg, width-6) + " "
		rule = StyleDim.Render("──") + StyleStatusBar.Render(msg) +
			StyleDim.Render(strings.Repeat("─", max(width-2-lipgloss.Width(msg), 0)))
	}
	return "  " + rule + "\n  " + strings.ReplaceAll(m.renderKeyBar(width), "\n", "\n  ")
}

func footerWidth(term int) int { return max(min(term-4, 120), 20) }
