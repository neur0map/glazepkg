package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/neur0map/glazepkg/internal/model"
)

type tabItem struct {
	Label  string
	Source string // "" means ALL excluding hidden sources; specific source filters to that
	Count  int
}

// hiddenFromAllSources are visible in their own tab but omitted from ALL.
var hiddenFromAllSources = map[model.Source]bool{
	model.SourceBrewCask: true,
}

func buildTabs(pkgs []model.Package) []tabItem {
	counts := make(map[string]int)
	allCount := 0
	for _, p := range pkgs {
		counts[string(p.Source)]++
		if !hiddenFromAllSources[p.Source] {
			allCount++
		}
	}

	tabs := []tabItem{
		{Label: "ALL", Source: "", Count: allCount},
	}

	// Fixed order
	sources := []struct {
		source model.Source
		label  string
	}{
		{model.SourceBrew, "brew"},
		{model.SourceBrewCask, "cask"},
		{model.SourcePacman, "pacman"},
		{model.SourceAUR, "aur"},
		{model.SourceApt, "apt"},
		{model.SourceDnf, "dnf"},
		{model.SourceSnap, "snap"},
		{model.SourcePip, "pip"},
		{model.SourcePipx, "pipx"},
		{model.SourceUv, "uv"},
		{model.SourceCargo, "cargo"},
		{model.SourceGo, "go"},
		{model.SourceNpm, "npm"},
		{model.SourcePnpm, "pnpm"},
		{model.SourceBun, "bun"},
		{model.SourceFlatpak, "flatpak"},
		{model.SourceMacPorts, "macports"},
		{model.SourcePkgsrc, "pkgsrc"},
		{model.SourceOpam, "opam"},
		{model.SourceGem, "gem"},
		{model.SourcePkg, "pkg"},
		{model.SourceComposer, "composer"},
		{model.SourceMas, "mas"},
		{model.SourceApk, "apk"},
		{model.SourceNix, "nix"},
		{model.SourceConda, "conda"},
		{model.SourceLuarocks, "luarocks"},
		{model.SourceXbps, "xbps"},
		{model.SourcePortage, "portage"},
		{model.SourceGuix, "guix"},
		{model.SourceWinget, "winget"},
		{model.SourceChocolatey, "choco"},
		{model.SourceNuget, "nuget"},
		{model.SourcePowerShell, "pwsh"},
		{model.SourceWindowsUpdates, "winupd"},
		{model.SourceScoop, "scoop"},
		{model.SourceMaven, "maven"},
		{model.SourceMise, "mise"},
		{model.SourceGvm, "gvm"},
		{model.SourceAM, "am"},
		{model.SourceLocal, "local"},
		{model.SourceQuicklisp, "quicklisp"},
		{model.SourceSoftwareUpdate, "swupd"},
		{model.SourceAqua, "aqua"},
		{model.SourceBin, "bin"},
		{model.SourceDotnetTool, "dotnet"},
	}

	for _, s := range sources {
		if c, ok := counts[string(s.source)]; ok && c > 0 {
			tabs = append(tabs, tabItem{
				Label:  s.label,
				Source: string(s.source),
				Count:  c,
			})
		}
	}

	return tabs
}

// renderTabs joins the tabs, starting a new line when the next one would not
// fit in width.
func renderTabs(tabs []tabItem, active, width int) string {
	sep := lipgloss.NewStyle().Foreground(ColorSubtext).Render(" · ")

	var b strings.Builder
	lineW := 0
	for i, t := range tabs {
		tab := renderTab(t, i == active)
		w := lipgloss.Width(tab)
		switch {
		case lineW == 0:
		case lineW+lipgloss.Width(sep)+w > width:
			b.WriteString("\n")
			lineW = 0
		default:
			b.WriteString(sep)
			lineW += lipgloss.Width(sep)
		}
		b.WriteString(tab)
		lineW += w
	}
	return b.String()
}

// renderTab renders a single tab as a pill. Active tabs use the source's
// theme color as a background (with the base color as foreground) so the
// currently-focused manager stands out at a glance. Inactive tabs are
// plain dim text with a dim count.
func renderTab(t tabItem, active bool) string {
	countStr := fmt.Sprintf("%d", t.Count)
	if active {
		bg := ColorBlue
		if t.Source != "" {
			if c, ok := ManagerColors[model.Source(t.Source)]; ok {
				bg = c
			}
		}
		name := lipgloss.NewStyle().
			Foreground(ColorBase).
			Background(bg).
			Bold(true).
			Padding(0, 1).
			Render(t.Label)
		count := lipgloss.NewStyle().
			Foreground(ColorBase).
			Background(bg).
			Padding(0, 1).
			Render(countStr)
		return name + count
	}
	name := lipgloss.NewStyle().Foreground(ColorSubtext).Padding(0, 1).Render(t.Label)
	count := lipgloss.NewStyle().Foreground(ColorSubtext).Faint(true).Padding(0, 1).Render(countStr)
	return name + count
}
