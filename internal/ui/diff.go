package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/neur0map/glazepkg/internal/model"
)

// diffLines is the whole diff; renderDiff shows the part that fits.
func (m Model) diffLines() []string {
	return strings.Split(strings.TrimRight(renderDiffView(m.currentDiff, m.diffSince), "\n"), "\n")
}

// diffHeight leaves out the title above the diff and the footer below it.
func (m Model) diffHeight() int { return max(m.height-6, 5) }

func (m Model) renderDiff() string {
	lines, hint := sliceScrollable(m.diffLines(), m.diffScroll, m.diffHeight())
	if hint != "" {
		lines = append(lines[:len(lines):len(lines)], StyleDim.Render("  "+hint))
	}
	return strings.Join(lines, "\n")
}

func (m *Model) scrollDiff(delta int) {
	last := max(len(m.diffLines())-(m.diffHeight()-1), 0) // the hint takes a line
	m.diffScroll = max(min(m.diffScroll+delta, last), 0)
}

func renderDiffView(diff model.Diff, since time.Time) string {
	var b strings.Builder

	ago := formatTimeAgo(since)
	b.WriteString(StyleNormal.Bold(true).Render(fmt.Sprintf("  Changes since last snapshot (%s)", since.Format("2006-01-02"))))
	b.WriteString(StyleDim.Render(fmt.Sprintf("  %s", ago)))
	b.WriteString("\n")
	b.WriteString(StyleDim.Render("  " + strings.Repeat("─", 75)))
	b.WriteString("\n\n")

	if len(diff.Added) == 0 && len(diff.Removed) == 0 && len(diff.Upgraded) == 0 {
		b.WriteString(StyleDim.Render("  No changes detected."))
		b.WriteString("\n")
		return b.String()
	}

	b.WriteString(StyleNormal.Render(fmt.Sprintf("  +%d added    %d upgraded    %d removed",
		len(diff.Added), len(diff.Upgraded), len(diff.Removed))))
	b.WriteString("\n\n")

	for _, p := range diff.Added {
		b.WriteString(StyleAdded.Render(fmt.Sprintf("  + %-30s %-15s %s", p.Name, p.Version, p.Source)))
		b.WriteString("\n")
	}

	for _, e := range diff.Upgraded {
		b.WriteString(StyleUpgrade.Render(fmt.Sprintf("  ↑ %-30s %-7s → %-7s %s", e.New.Name, e.Old.Version, e.New.Version, e.New.Source)))
		b.WriteString("\n")
	}

	for _, p := range diff.Removed {
		b.WriteString(StyleRemoved.Render(fmt.Sprintf("  - %-30s %-15s %s", p.Name, p.Version, p.Source)))
		b.WriteString("\n")
	}

	return b.String()
}
