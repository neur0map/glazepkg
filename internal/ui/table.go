package ui

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/neur0map/glazepkg/internal/model"
)

const badgeWidth = 8 // fixed visual width for all manager badges

// columnWidths fits the name and version columns to what they hold and leaves
// the description at least half. Both include the gap after them.
func columnWidths(usable int, names, versions func(i int) string, n int) (name, version int) {
	for i := range n {
		name = max(name, utf8.RuneCountInString(names(i)))
		version = max(version, utf8.RuneCountInString(versions(i)))
	}
	name = max(min(name+4, usable*34/100), 15)       // marker and gap
	version = max(min(version+4, usable*20/100), 12) // arrow and gap
	return name, version
}

// renderPackageTable draws the visible part of the list, width columns wide.
func (m Model) renderPackageTable(width int, showSize bool) string {
	pkgs := m.filteredPkgs
	usable := max(width-2, 45) // the cursor bar takes two columns

	colName, colVer := columnWidths(usable,
		func(i int) string { return pkgs[i].Name },
		func(i int) string { return pkgs[i].Version }, len(pkgs))
	colBadge := badgeWidth + 2
	colDesc := usable - colName - colVer - colBadge

	lastCol := "DESCRIPTION"
	if showSize {
		lastCol = "SIZE"
	}
	lines := []string{
		"  " + padCell(StyleTableHeader.Render("PACKAGE"), colName) +
			padCell(StyleTableHeader.Render("VERSION"), colVer) +
			padCell(StyleTableHeader.Render("MANAGER"), colBadge) +
			StyleTableHeader.Render(lastCol),
		StyleDim.Render("  " + strings.Repeat("─", usable)),
	}

	bold := func(c lipgloss.TerminalColor) lipgloss.Style { return lipgloss.NewStyle().Foreground(c).Bold(true) }
	accent := bold(ColorBlue).Render("▎") + " "

	height := max(m.tableHeight, 1)
	for i := m.scroll; i < min(m.scroll+height, len(pkgs)); i++ {
		p := pkgs[i]
		marked := m.selections[p.Key()]
		upgrading := m.upgradingPkgName != "" && p.Name == m.upgradingPkgName
		removing := m.removingPkgName != "" && p.Name == m.removingPkgName

		nameStyle, rest, arrow := StyleNormal, StyleDim, bold(ColorGreen)
		gutter, marker := "  ", ""
		if m.multiSelect {
			marker = "○ "
		}
		switch {
		case marked:
			nameStyle, marker = lipgloss.NewStyle().Foreground(ColorPurple), "● "
			rest = nameStyle
			if i == m.cursor {
				nameStyle = nameStyle.Bold(true).Underline(true)
				rest = nameStyle
			}
		case i == m.cursor:
			nameStyle, rest = StyleSelected, StyleSelected
		case upgrading:
			nameStyle, marker = bold(ColorYellow), "▸ "
			rest, arrow = nameStyle, nameStyle
		case removing:
			nameStyle, marker = bold(ColorRed), "✗ "
			rest = nameStyle
		}
		if i == m.cursor {
			gutter = accent
		}

		ver := rest.Render(truncate(p.Version, colVer-4))
		if p.LatestVersion != "" && p.LatestVersion != p.Version {
			ver += " " + arrow.Render("↑")
		}

		last := p.Description
		if showSize {
			last = p.Size
			if !marked && !upgrading && !removing {
				rest = bold(ColorYellow)
			}
		} else if len(p.RequiredBy) > 0 {
			last = "req by " + strings.Join(p.RequiredBy, ", ")
			if p.Description != "" {
				last += " — " + p.Description
			}
		}

		lines = append(lines, gutter+
			padCell(nameStyle.Render(marker+truncate(p.Name, colName-2-lipgloss.Width(marker))), colName)+
			padCell(ver, colVer)+
			padCell(renderFixedBadge(p.Source), colBadge)+
			rest.Render(truncate(last, colDesc)))
	}

	if total := len(pkgs); total > height {
		lines = append(lines, StyleDim.Render(fmt.Sprintf("  %d/%d (%d%%)", m.cursor+1, total, (m.cursor+1)*100/total)))
	}
	return strings.Join(lines, "\n")
}

// padCell pads a styled string to exact visual width.
func padCell(s string, width int) string {
	vis := lipgloss.Width(s)
	if vis >= width {
		return s
	}
	return s + strings.Repeat(" ", width-vis)
}

// renderFixedBadge returns a badge padded to badgeWidth visual characters.
func renderFixedBadge(source model.Source) string {
	color, ok := ManagerColors[source]
	if !ok {
		color = ColorSubtext
	}
	label := sourceLabel(source)
	// Center the label within badgeWidth by padding inside the badge
	inner := badgeWidth - 2 // subtract the 1-char padding on each side from StyleBadge
	if len(label) < inner {
		pad := inner - len(label)
		left := pad / 2
		right := pad - left
		label = strings.Repeat(" ", left) + label + strings.Repeat(" ", right)
	}
	return StyleBadge.
		Foreground(ColorBase).
		Background(color).
		Render(label)
}

// truncate puts s on one line of at most max columns. It counts what the
// terminal draws, not bytes: half a character has no width a terminal agrees
// on, and the border after it moves (#70).
func truncate(s string, max int) string {
	return ansi.Truncate(strings.Join(strings.Fields(s), " "), max, "…")
}

func formatTimeAgo(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 30*24*time.Hour:
		days := int(d.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	case d < 365*24*time.Hour:
		months := int(d.Hours() / 24 / 30)
		if months == 1 {
			return "1 month ago"
		}
		return fmt.Sprintf("%d months ago", months)
	default:
		return t.Format("2006-01-02")
	}
}
