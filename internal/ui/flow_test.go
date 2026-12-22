package ui

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/neur0map/glazepkg/internal/model"
)

// press sends keys the way Bubble Tea does, through Update.
func press(m *Model, keys ...string) *Model {
	named := map[string]tea.KeyType{
		"enter": tea.KeyEnter, "esc": tea.KeyEsc, "tab": tea.KeyTab,
		"up": tea.KeyUp, "down": tea.KeyDown, "space": tea.KeySpace,
	}
	for _, k := range keys {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		if t, ok := named[k]; ok {
			msg = tea.KeyMsg{Type: t}
			if k == "space" {
				msg.Runes = []rune{' '}
			}
		}
		next, _ := m.Update(msg)
		n := next.(Model)
		m = &n
	}
	return m
}

func sudoWants(t *testing.T, password bool) {
	old := sudoAsks
	sudoAsks = func() bool { return password }
	t.Cleanup(func() { sudoAsks = old })
}

func screen(m *Model) string { return stripAnsi(m.View()) }

func TestListUsesTheWholeScreen(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {100, 30}, {120, 50}, {200, 60}} {
		m := listModel(t, size[0], size[1], 200)
		for _, state := range []string{"list", "filter", "message", "upgrading"} {
			switch state {
			case "filter":
				m = press(m, "/", "p")
			case "message":
				m = press(m, "enter")
				m.statusMsg = "snapshot saved"
			case "upgrading":
				m.upgradeNotifMsg = "upgrading pkg-01..."
				m = press(m, "down")
			}
			if h := lipgloss.Height(m.View()); h != size[1] {
				t.Errorf("%v %s: the frame is %d lines", size, state, h)
			}
		}
	}
	if m := listModel(t, 80, 24, 200); m.tableHeight < 8 {
		t.Errorf("only %d packages fit in 80x24", m.tableHeight)
	}
}

func TestMessageLeavesTheKeysAlone(t *testing.T) {
	m := listModel(t, 80, 30, 5)
	m.statusMsg = "rescan complete — 5 packages"
	for _, want := range []string{"rescan complete", "/ search", "? help", "q quit", "t theme"} {
		if !strings.Contains(screen(m), want) {
			t.Errorf("the list lost %q", want)
		}
	}
	m = press(m, "enter")
	m.statusMsg = "description saved"
	if s := screen(m); strings.Count(s, "description saved") != 1 || !strings.Contains(s, "esc back") {
		t.Errorf("detail view:\n%s", s)
	}
}

func TestVersionsAreNotCutWhileThereIsRoom(t *testing.T) {
	m := listModel(t, 120, 30, 3)
	m.allPkgs[0].Version = "2:1.24.0-1.fc44"
	m.applyFilter()
	if !strings.Contains(screen(m), "2:1.24.0-1.fc44") {
		t.Errorf("version cut:\n%s", screen(m))
	}
}

func TestSizeFilterLeavesOutUnknownSizes(t *testing.T) {
	m := listModel(t, 100, 30, 3)
	m.allPkgs[1].SizeBytes, m.allPkgs[1].Size = 5000, "5 KB"
	m = press(m, "f")
	if len(m.filteredPkgs) != 1 || !strings.Contains(m.statusMsg, "2 more") {
		t.Errorf("%d packages, message %q", len(m.filteredPkgs), m.statusMsg)
	}
}

func removeDialog(t *testing.T, password bool) *Model {
	t.Helper()
	sudoWants(t, password)
	m := listModel(t, 100, 40, 3)
	m.pendingRemove = &removeRequest{
		pkg: m.allPkgs[0], cmd: exec.Command("sudo", "plain"), cmdStr: "sudo plain",
		deepCmd: exec.Command("sudo", "deep"), deepCmdStr: "sudo deep", privileged: true,
	}
	m.openConfirm(ModalConfirmRemove, true)
	return m
}

func TestPasswordGoesWhereItIsTyped(t *testing.T) {
	m := press(removeDialog(t, true), "enter")
	if m.removeInFlight {
		t.Fatal("ran without a password")
	}
	m = press(m, "j", "k", "l") // letters, not movements
	if got := m.passwordInput.Value(); got != "jkl" || m.removeMode != 0 {
		t.Fatalf("password %q, mode %d", got, m.removeMode)
	}
	m = press(m, "down")
	if m.removeMode != 1 || !strings.Contains(stripAnsi(m.modalBox()), "sudo deep") {
		t.Fatal("down did not choose the removal with dependencies")
	}
	if m = press(m, "enter"); !m.removeInFlight {
		t.Fatal("enter after the password did not confirm")
	}
	m.removeCancel()
}

func TestNoPasswordFieldWhenSudoAsksNothing(t *testing.T) {
	m := removeDialog(t, false)
	if m.modalAnim = 1; strings.Contains(screen(m), "your password") {
		t.Fatal("asked for a password sudo doesn't want")
	}
	if m = press(m, "enter"); m.removeInFlight || m.pendingRemove != nil {
		t.Fatal("a stray enter removed something")
	}
	if m = press(removeDialog(t, false), "y"); !m.removeInFlight {
		t.Fatal("y did not confirm")
	}
	m.removeCancel()
}

func TestCancelNamesWhatWasCancelled(t *testing.T) {
	m := listModel(t, 100, 40, 1)
	m.pendingUpgrade = &upgradeRequest{pkg: m.allPkgs[0], cmd: exec.Command("true"), opLabel: "install"}
	m.openConfirm(ModalConfirmUpgrade, false)
	if m = press(m, "esc"); m.statusMsg != "install cancelled" {
		t.Errorf("message = %q", m.statusMsg)
	}
}

func TestMarkingShowsAndEnds(t *testing.T) {
	m := press(listModel(t, 100, 40, 3), "m")
	if n := strings.Count(screen(m), "○ pkg-"); n != 3 {
		t.Errorf("%d rows can be marked, want 3", n)
	}
	if m = press(m, "x"); !strings.Contains(m.statusMsg, "space") {
		t.Errorf("message = %q", m.statusMsg)
	}
	if m = press(m, "space", "esc"); m.multiSelect || m.selectionCount() != 0 {
		t.Error("esc did not end the marking")
	}
}

func TestArrowsMoveWhileFiltering(t *testing.T) {
	m := press(listModel(t, 100, 40, 9), "/", "p", "k", "down", "down")
	if m.cursor != 2 || m.filterInput.Value() != "pk" {
		t.Errorf("cursor %d, filter %q", m.cursor, m.filterInput.Value())
	}
}

func TestDiffScrolls(t *testing.T) {
	m := listModel(t, 100, 30, 1)
	m.statusMsg = "computing diff..."
	var d model.Diff
	for i := range 80 {
		d.Added = append(d.Added, model.Package{Name: fmt.Sprintf("new-%02d", i), Version: "1", Source: model.SourceNpm})
	}
	next, _ := m.Update(diffComputedMsg{diff: d})
	n := next.(Model)
	m = &n
	if s := screen(m); !strings.Contains(s, "new-00") || !strings.Contains(s, "+80 added") || strings.Contains(s, "computing") {
		t.Fatalf("top of the diff:\n%s", s)
	}
	m = press(m, "G")
	if s := screen(m); !strings.Contains(s, "new-79") || lipgloss.Height(m.View()) > 30 {
		t.Fatalf("end of the diff, %d lines:\n%s", lipgloss.Height(m.View()), s)
	}
	last := m.diffScroll
	if m = press(m, "down", "up"); m.diffScroll != last-1 {
		t.Errorf("scrolled past the end: %d, then %d", last, m.diffScroll)
	}
}

func TestSearchSaysWhichManagerFailed(t *testing.T) {
	m := listModel(t, 100, 30, 1)
	m.enterSearchView()
	m.searchPending = 2
	m.handleSearchResult(searchResultMsg{source: model.SourceDnf, err: errors.New("mirror is down")})
	_, nothing := exec.Command("sh", "-c", "exit 1").Output()
	m.handleSearchResult(searchResultMsg{source: model.SourcePacman, err: nothing})
	if m.statusMsg != "no answer from dnf" {
		t.Errorf("message = %q", m.statusMsg)
	}
}

func TestOpenPageFollowsAnUpgrade(t *testing.T) {
	m := press(listModel(t, 100, 40, 1), "enter")
	m.detailPkg.LatestVersion = "2.0"
	p := m.allPkgs[0]
	p.Version = "2.0"
	next, _ := m.Update(managerRescanMsg{source: p.Source, pkgs: []model.Package{p}})
	if d := next.(Model).detailPkg; d.Version != "2.0" || d.LatestVersion != "" {
		t.Errorf("page still shows %s with update %q", d.Version, d.LatestVersion)
	}
}

func TestThemePreviewKeepsItsColours(t *testing.T) {
	behind := StyleSelected.Render("list")
	kept := overlay(behind, "x", 10, 3, func(s string) string { return s })
	if !strings.Contains(kept, behind) {
		t.Error("the preview lost its colours")
	}
	if got := lipgloss.Width(Overlay("日本語日本語", "ab", 12, 1)); got != 12 {
		t.Errorf("wide characters shift the window: %d columns", got)
	}
}
