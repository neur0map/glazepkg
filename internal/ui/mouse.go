package ui

import (
	"regexp"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const wheelStep = 3

func (m *Model) enableMouse() tea.Cmd {
	if !m.appConfig.Appearance.Mouse {
		return nil
	}
	return tea.EnableMouseCellMotion
}

// handleMouse maps the wheel and left clicks onto what the keys already do. A
// click is looked up in the frame on screen, so there are no positions to keep
// in step with the layout.
func (m *Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if msg.Action != tea.MouseActionPress {
		return m, nil
	}
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		return m.scrollBy(-wheelStep)
	case tea.MouseButtonWheelDown:
		return m.scrollBy(wheelStep)
	case tea.MouseButtonLeft:
		if m.modal != ModalNone {
			return m.clickModal(msg.X, msg.Y)
		}
		return m.clickView(msg.X, msg.Y)
	}
	return m, nil
}

func (m *Model) scrollBy(delta int) (tea.Model, tea.Cmd) {
	switch m.modal {
	case ModalNone:
	case ModalDeps, ModalPkgHelp, ModalQueue, ModalExport, ModalTheme:
		k := tea.KeyMsg{Type: tea.KeyDown}
		if delta < 0 {
			k.Type = tea.KeyUp
		}
		steps := 1 // the pickers are short
		if m.modal == ModalDeps || m.modal == ModalPkgHelp {
			steps = wheelStep
		}
		for range steps {
			m.handleModalKey(k)
		}
		return m, nil
	case ModalConfirmBatch:
		m.batchScroll = max(m.batchScroll+delta, 0)
		return m, nil
	default:
		return m, nil
	}

	switch m.view {
	case viewList:
		m.cursor = max(min(m.cursor+delta, len(m.filteredPkgs)-1), 0)
		m.scroll = m.calculateScroll()
	case viewSearch:
		m.searchCursor = max(min(m.searchCursor+delta, m.searchRowCount()-1), 0)
	case viewDiff:
		m.scrollDiff(delta)
	}
	return m, nil
}

func (m *Model) clickView(x, y int) (tea.Model, tea.Cmd) {
	lines := strings.Split(stripAnsi(m.View()), "\n")
	y += max(len(lines)-m.height, 0) // Bubble Tea drops the top of a tall frame
	if y >= len(lines) {
		return m, nil
	}
	line := lines[y]

	if m.isKeyBar(line) {
		if k, ok := keyHintAt(line, x); ok {
			return m.handleKey(k)
		}
		return m, nil
	}

	header := -1
	for i, l := range lines {
		if strings.Contains(l, "PACKAGE") && strings.Contains(l, "VERSION") {
			header = i
			break
		}
	}
	row := y - header - 2 // the header and the rule under it

	switch m.view {
	case viewList:
		if header < 0 {
			return m, nil
		}
		if y < header {
			for i, t := range m.tabs {
				tab := stripAnsi(renderTab(t, false))
				if within(line, tab, x) || within(line, tab, x-1) || within(line, tab, x+1) {
					m.selectTab(i)
					break
				}
			}
			return m, nil
		}
		i := m.scroll + row
		if row < 0 || row >= m.tableHeight || i >= len(m.filteredPkgs) {
			return m, nil
		}
		m.filtering = false
		m.filterInput.Blur()
		again := i == m.cursor
		m.cursor = i
		if m.multiSelect {
			m.toggleSelection()
			return m, nil
		}
		if again {
			return m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
		}
		// Keep the list still: moving it under the pointer would make a second
		// click land on another package.

	case viewSearch:
		if strings.Contains(line, stripAnsi(m.searchInput.Prompt)) && (header < 0 || y < header) {
			return m, m.searchInput.Focus()
		}
		start, height := m.searchWindow()
		i := start + row
		if header < 0 || row < 0 || row >= height || i >= m.searchRowCount() {
			return m, nil
		}
		m.searchInput.Blur()
		again := i == m.searchCursor
		m.searchCursor, m.searchScroll = i, start
		if !again {
			return m, nil
		}
		if g, e := m.searchRowAt(i); e < 0 && len(m.searchResults[g].entries) > 1 {
			m.toggleOrSelectSearch()
			return m, nil
		}
		return m, m.installFromSearch()

	case viewDetail:
		if !m.editingDesc && within(line, "← "+m.detailPkg.Name, x) {
			m.view = viewList
		}
	}
	return m, nil
}

func (m *Model) clickModal(x, y int) (tea.Model, tea.Cmd) {
	// A modal still growing under the pointer must not take the second half of
	// a double click as its answer.
	if !m.modalOpening || m.modalAnim < 1 {
		return m, nil
	}
	esc := tea.KeyMsg{Type: tea.KeyEsc}
	enter := tea.KeyMsg{Type: tea.KeyEnter}

	box := strings.Split(stripAnsi(m.modalBox()), "\n")
	w := lipgloss.Width(box[0])
	x -= max((m.width-w)/2, 0)
	y -= max((m.height-len(box))/2, 0)
	if m.modal == ModalHelp || x < 0 || x >= w || y < 0 || y >= len(box) {
		return m.handleModalKey(esc)
	}
	line := box[y]

	if y == len(box)-2 { // the footer
		if k, ok := keyHintAt(line, x); ok {
			return m.handleModalKey(k)
		}
		return m, nil
	}

	switch m.modal {
	case ModalConfirmUpgrade, ModalConfirmRemove, ModalConfirmBatch:
		if m.modal == ModalConfirmRemove && within(line, removeOnly, x) {
			m.removeMode = 0
		} else if m.modal == ModalConfirmRemove && within(line, removeWithDeps, x) {
			m.removeMode = 1
		}
		const yes, no = "  Yes  ", "  No  "
		if !strings.Contains(line, yes+"   "+no) {
			return m, nil
		}
		focus := focusYes
		switch {
		case within(line, yes, x):
		case within(line, no, x):
			focus = focusNo
		default:
			return m, nil
		}
		m.passwordInput.Blur()
		m.confirmFocus = focus
		return m.handleModalKey(enter)

	case ModalExport:
		if i := itemAt(line, exportFormats); i >= 0 {
			m.exportCursor = i
			return m.handleModalKey(enter)
		}
	case ModalDeps:
		if i := itemAt(line, append(append([]string{}, m.detailPkg.DependsOn...), m.detailPkg.RequiredBy...)); i >= 0 {
			again := i == m.depsCursor
			m.depsScroll, _ = m.depsWindow()
			m.depsCursor = i
			if again {
				return m.handleModalKey(enter)
			}
		}
	case ModalQueue:
		var labels []string
		for _, op := range m.opQueue {
			labels = append(labels, op.label())
		}
		if i := itemAt(line, labels); i >= 0 {
			m.queueCursor = i
		}
	case ModalTheme:
		var names []string
		for _, t := range m.themeList {
			names = append(names, t.Name)
		}
		if i := itemAt(line, names); i >= 0 {
			again := i == m.themeCursor
			m.themeCursor = i
			if again {
				return m.handleModalKey(enter)
			}
			ApplyTheme(m.themeList[i])
			m.refreshInputStyles()
		}
	}
	return m, nil
}

// within reports whether column x falls on part, where line shows it.
func within(line, part string, x int) bool {
	i := strings.Index(line, part)
	if i < 0 {
		return false
	}
	start := lipgloss.Width(line[:i])
	return x >= start && x < start+lipgloss.Width(part)
}

var rowMarker = regexp.MustCompile(`^(?:[●▸>]|\d+\.) `)

// itemAt returns which item a modal row shows, or -1.
func itemAt(line string, items []string) int {
	text := strings.TrimSpace(strings.Trim(line, "│"))
	bare := strings.TrimSpace(rowMarker.ReplaceAllString(text, ""))
	for i, item := range items {
		if item == text || item == bare {
			return i
		}
	}
	return -1
}

// isKeyBar reports whether line is one of the lines of key hints.
func (m *Model) isKeyBar(line string) bool {
	line = strings.TrimSpace(line)
	width := m.width - 4
	if m.view == viewList || m.view == viewDiff {
		width = footerWidth(m.width)
	}
	for _, bar := range strings.Split(stripAnsi(m.renderKeyBar(width)), "\n") {
		if bar != "" && line == strings.TrimSpace(bar) {
			return true
		}
	}
	return false
}

var keyHint = regexp.MustCompile(`(\S+) \S+(?: \S+)*`)

// keyHintAt returns the key named by the "key action" hint under column x.
// Hints for several keys, like "j/k navigate", have nothing to press.
func keyHintAt(line string, x int) (tea.KeyMsg, bool) {
	line = strings.NewReplacer(" · ", "   ", "│", " ").Replace(line)
	for _, at := range keyHint.FindAllStringSubmatchIndex(line, -1) {
		start := lipgloss.Width(line[:at[0]])
		if x < start || x >= start+lipgloss.Width(line[at[0]:at[1]]) {
			continue
		}
		switch name := line[at[2]:at[3]]; name {
		case "enter":
			return tea.KeyMsg{Type: tea.KeyEnter}, true
		case "esc":
			return tea.KeyMsg{Type: tea.KeyEsc}, true
		case "tab":
			return tea.KeyMsg{Type: tea.KeyTab}, true
		case "space":
			return tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}, true
		default:
			if len(name) == 1 {
				return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(name)}, true
			}
		}
		return tea.KeyMsg{}, false
	}
	return tea.KeyMsg{}, false
}
