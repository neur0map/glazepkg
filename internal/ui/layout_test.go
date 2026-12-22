package ui

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/neur0map/glazepkg/internal/model"
)

// listModel is a scanned list of n packages spread over ten managers.
func listModel(t *testing.T, w, h, n int, descs ...string) *Model {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	srcs := []model.Source{
		model.SourceNpm, model.SourcePip, model.SourceCargo, model.SourceGo, model.SourceFlatpak,
		model.SourceUv, model.SourceBun, model.SourceGem, model.SourceMise, model.SourceBrew,
	}
	m := NewModel("dev")
	m.scanning = false
	for i := 0; i < n; i++ {
		p := model.Package{Name: fmt.Sprintf("pkg-%02d", i), Version: "1.2.3", Source: srcs[i%len(srcs)]}
		if len(descs) > 0 {
			p.Description = descs[i%len(descs)]
		}
		m.allPkgs = append(m.allPkgs, p)
	}
	m.tabs = buildTabs(m.allPkgs)
	m.applyFilter()
	next, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	m = next.(Model)
	return &m
}

// The right border stays in one column whatever a description holds (#70).
func TestListBordersStayAligned(t *testing.T) {
	descs := []string{
		strings.Repeat("plain words ", 20),
		strings.Repeat("日本語の説明文", 20),
		strings.Repeat("Éditeur évolué ", 20),
		"tab\there\nand a second line",
	}
	for _, w := range []int{60, 80, 100, 101, 130} {
		m := listModel(t, w, 40, 40, descs...)
		view := m.View()
		if !utf8.ValidString(view) {
			t.Errorf("width %d: a character was cut in half", w)
		}
		rows, edge, header := 0, 0, 0
		for _, line := range strings.Split(stripAnsi(view), "\n") {
			if !strings.HasSuffix(line, "│") {
				continue
			}
			rows++
			if strings.Contains(line, "PACKAGE") {
				header = rows
			}
			if strings.Contains(line, "/40 (") && rows != header+m.tableHeight+2 {
				t.Errorf("width %d: %d lines under the header, want one per row", w, rows-header)
			}
			if edge == 0 {
				edge = lipgloss.Width(line)
			}
			if got := lipgloss.Width(line); got != edge {
				t.Errorf("width %d: border at %d, want %d: %q", w, got, edge, line)
			}
		}
		if header == 0 {
			t.Errorf("width %d: no table", w)
		}
	}
}

// Too many tabs for one line break between tabs, never inside one.
func TestTabsWrapBetweenTabs(t *testing.T) {
	m := listModel(t, 80, 40, 40)
	lines := strings.Split(stripAnsi(renderTabs(m.tabs, 0, 60)), "\n")
	if len(lines) < 2 {
		t.Fatalf("got %d line, want a wrap", len(lines))
	}
	all := strings.Join(lines, "\n")
	for _, tab := range m.tabs {
		if want := fmt.Sprintf(" %s  %d ", tab.Label, tab.Count); !strings.Contains(all, want) {
			t.Errorf("tab %q was split", want)
		}
	}
	for _, line := range lines {
		if lipgloss.Width(line) > 60 || strings.HasPrefix(strings.TrimSpace(line), "·") {
			t.Errorf("bad tab line %q", line)
		}
	}
}
