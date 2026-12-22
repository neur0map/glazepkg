package ui

import (
	"os/exec"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/neur0map/glazepkg/internal/config"
	"github.com/neur0map/glazepkg/internal/model"
)

// clickOn left-clicks the first place the screen shows text, the way the
// terminal reports it.
func clickOn(t *testing.T, m *Model, text string) tea.Cmd {
	t.Helper()
	lines := strings.Split(stripAnsi(m.View()), "\n")
	lines = lines[max(len(lines)-m.height, 0):]
	for y, line := range lines {
		if i := strings.Index(line, text); i >= 0 {
			_, cmd := m.handleMouse(tea.MouseMsg{
				X: lipgloss.Width(line[:i]), Y: y,
				Button: tea.MouseButtonLeft, Action: tea.MouseActionPress,
			})
			return cmd
		}
	}
	t.Fatalf("%q is not on screen:\n%s", text, strings.Join(lines, "\n"))
	return nil
}

func wheel(m *Model, b tea.MouseButton) {
	m.handleMouse(tea.MouseMsg{Button: b, Action: tea.MouseActionPress})
}

func TestMouseList(t *testing.T) {
	for _, h := range []int{40, 20} { // 20 is shorter than the frame
		m := listModel(t, 80, h, 40)

		wheel(m, tea.MouseButtonWheelDown)
		if m.cursor != wheelStep {
			t.Fatalf("wheel: cursor = %d", m.cursor)
		}
		for range 30 {
			wheel(m, tea.MouseButtonWheelDown)
		}
		if m.cursor != 39 {
			t.Fatalf("wheel ran past the end: %d", m.cursor)
		}

		clickOn(t, m, "pkg-37")
		if got := m.filteredPkgs[m.cursor].Name; got != "pkg-37" || m.view != viewList {
			t.Fatalf("height %d: first click chose %s, view %d", h, got, m.view)
		}
		clickOn(t, m, "pkg-37")
		if m.view != viewDetail || m.detailPkg.Name != "pkg-37" {
			t.Fatalf("height %d: second click did not open it", h)
		}
		clickOn(t, m, "← pkg-37")
		if m.view != viewList {
			t.Fatal("the back arrow did not go back")
		}
	}
}

func TestMouseTabsAndKeyBar(t *testing.T) {
	m := listModel(t, 80, 40, 40)
	clickOn(t, m, "flatpak  4") // on the second line of tabs
	if got := m.tabs[m.activeTab].Label; got != "flatpak" {
		t.Fatalf("tab = %s", got)
	}
	for _, p := range m.filteredPkgs {
		if p.Source != model.SourceFlatpak {
			t.Fatalf("%s is in the flatpak tab", p.Source)
		}
	}

	clickOn(t, m, "/ search")
	if !m.filtering {
		t.Fatal("the search hint did nothing")
	}
	clickOn(t, m, "pkg-14")
	if m.filtering || m.filteredPkgs[m.cursor].Name != "pkg-14" {
		t.Fatal("a click on a row should leave the search and choose the row")
	}

	clickOn(t, m, "m select")
	clickOn(t, m, "pkg-24")
	clickOn(t, m, "pkg-34")
	if m.selectionCount() != 2 {
		t.Fatalf("%d selected, want 2", m.selectionCount())
	}
}

func TestMouseConfirm(t *testing.T) {
	open := func() *Model {
		m := listModel(t, 80, 40, 10)
		m.pendingUpgrade = &upgradeRequest{pkg: m.allPkgs[0], cmd: exec.Command("true"), cmdStr: "true"}
		m.confirmFocus = 1
		m.openModal(ModalConfirmUpgrade)
		return m
	}

	m := open()
	m.modalAnim = 0.95
	clickOn(t, m, "Yes")
	if m.upgradeInFlight || !m.modalOpening {
		t.Fatal("a click was taken while the modal was still opening")
	}
	m.modalAnim = 1
	clickOn(t, m, "command:")
	if m.upgradeInFlight || !m.modalOpening {
		t.Fatal("a click beside the buttons did something")
	}
	clickOn(t, m, "Yes")
	if !m.upgradeInFlight {
		t.Fatal("Yes did not start the upgrade")
	}
	m.upgradeCancel()

	for _, target := range []string{"No  ", "esc cancel", "GlazePKG"} { // the last is outside
		m = open()
		m.titleReveal = 99
		m.modalAnim = 1
		clickOn(t, m, target)
		if m.upgradeInFlight || m.pendingUpgrade != nil || m.modalOpening {
			t.Errorf("%q did not cancel", target)
		}
	}
}

// A privileged removal without a password must ask for it, not run.
func TestMouseYesStillNeedsPassword(t *testing.T) {
	m := listModel(t, 80, 40, 10)
	cmd := exec.Command("sudo", "-S", "true")
	m.pendingRemove = &removeRequest{pkg: m.allPkgs[0], cmd: cmd, cmdStr: "true", privileged: true}
	sudoWants(t, true)
	m.openConfirm(ModalConfirmRemove, true)
	m.modalAnim = 1
	clickOn(t, m, "Yes")
	if m.removeInFlight || m.confirmFocus != focusPassword {
		t.Fatalf("in flight %v, focus %d", m.removeInFlight, m.confirmFocus)
	}
}

func TestMousePickers(t *testing.T) {
	m := listModel(t, 100, 40, 10)
	t.Cleanup(func() { ApplyTheme(config.ResolveTheme("tokyo-night")) })
	m.openThemePicker()
	m.modalAnim = 1
	clickOn(t, m, "Dracula")
	if got := m.themeList[m.themeCursor].ID; got != "dracula" {
		t.Fatalf("theme = %s", got)
	}
	clickOn(t, m, "Dracula")
	if m.appConfig.Appearance.Theme != "dracula" || m.modalOpening {
		t.Fatal("the second click did not apply the theme")
	}
}

func TestMouseDepsStayPutUnderThePointer(t *testing.T) {
	m := listModel(t, 100, 24, 40)
	m.view = viewDetail
	m.detailPkg = m.allPkgs[0]
	for _, p := range m.allPkgs[1:] {
		m.detailPkg.DependsOn = append(m.detailPkg.DependsOn, p.Name)
	}
	m.depsCursor = 38
	m.openModal(ModalDeps)
	m.modalAnim = 1
	row := func() int {
		above, _, _ := strings.Cut(stripAnsi(m.modalBox()), "pkg-32")
		return strings.Count(above, "\n")
	}
	before := row()
	clickOn(t, m, "pkg-32")
	if after := row(); after != before {
		t.Fatalf("the list moved from line %d to %d", before, after)
	}
	clickOn(t, m, "pkg-32")
	if m.detailPkg.Name != "pkg-32" {
		t.Fatalf("opened %s", m.detailPkg.Name)
	}
}

func TestMouseInstallSearch(t *testing.T) {
	m := listModel(t, 100, 40, 1)
	m.enterSearchView()
	m.searchInput.SetValue("rip")
	m.searchInput.Blur()
	m.searchResults = []searchResultGroup{
		{name: "ripgrep", entries: []model.Package{
			{Name: "ripgrep", Version: "15.2.0", Source: model.SourceCargo},
			{Name: "ripgrep", Version: "15.1.0", Source: model.SourceNpm},
		}},
		{name: "ripsecrets", entries: []model.Package{{Name: "ripsecrets", Version: "0.1.9", Source: model.SourceCargo}}},
	}
	clickOn(t, m, "ripgrep")
	if !m.searchResults[0].expanded {
		t.Fatal("a click on the chosen group did not expand it")
	}
	clickOn(t, m, "ripsecrets")
	if m.searchCursor != 3 || m.modal != ModalNone {
		t.Fatalf("cursor = %d, modal = %d", m.searchCursor, m.modal)
	}
	clickOn(t, m, "search: ")
	if !m.searchInput.Focused() {
		t.Fatal("the search box did not take the click")
	}
}

func TestMouseCanBeTurnedOff(t *testing.T) {
	m := listModel(t, 80, 40, 1)
	if m.enableMouse() == nil {
		t.Fatal("the mouse should be on by default")
	}
	m.appConfig.Appearance.Mouse = false
	if m.enableMouse() != nil {
		t.Fatal("mouse = false was ignored")
	}
}
