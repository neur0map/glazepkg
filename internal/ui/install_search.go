package ui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/neur0map/glazepkg/internal/manager"
	"github.com/neur0map/glazepkg/internal/model"
)

func (m *Model) enterSearchView() tea.Cmd {
	m.view = viewSearch
	m.searchInput.SetValue("")
	m.searchInput.Focus()
	m.searchResults = nil
	m.searchCursor = 0
	m.searchScroll = 0
	m.searchActive = false
	m.searchPending = 0
	return textinput.Blink
}

func (m *Model) executeSearch() tea.Cmd {
	query := strings.TrimSpace(m.searchInput.Value())
	if query == "" {
		return nil
	}

	m.searchActive = true
	m.searchResults = nil
	m.searchCursor = 0
	m.searchScroll = 0
	m.searchInput.Blur()
	m.searchPending = 0
	m.searchFailed = nil

	mgrs := manager.Enabled()
	var cmds []tea.Cmd
	for _, mgr := range mgrs {
		searcher, ok := mgr.(manager.Searcher)
		if !ok || !mgr.Available() {
			continue
		}
		m.searchPending++
		s := searcher
		source := mgr.Name()
		cmds = append(cmds, func() tea.Msg {
			pkgs, err := s.Search(query)
			return searchResultMsg{source: source, pkgs: pkgs, err: err}
		})
	}

	if len(cmds) == 0 {
		m.searchActive = false
		m.statusMsg = "no managers support search"
		return nil
	}

	cmds = append(cmds, m.spinner.Tick)
	return tea.Batch(cmds...)
}

func (m *Model) handleSearchResult(msg searchResultMsg) {
	m.searchPending--
	if manager.SearchError(msg.err) != nil {
		m.searchFailed = append(m.searchFailed, string(msg.source))
		m.statusMsg = "no answer from " + strings.Join(m.searchFailed, ", ")
	}
	if len(msg.pkgs) > 0 {
		m.mergeSearchResults(msg.pkgs)
	}
	if m.searchPending <= 0 {
		m.searchActive = false
		m.searchPending = 0
	}
}

func (m *Model) mergeSearchResults(pkgs []model.Package) {
	groupIdx := make(map[string]int)
	for i, g := range m.searchResults {
		groupIdx[g.name] = i
	}

	for _, p := range pkgs {
		if idx, ok := groupIdx[p.Name]; ok {
			m.searchResults[idx].entries = append(m.searchResults[idx].entries, p)
		} else {
			groupIdx[p.Name] = len(m.searchResults)
			m.searchResults = append(m.searchResults, searchResultGroup{
				name:    p.Name,
				entries: []model.Package{p},
			})
		}
	}

	// Each group leads with the manager a bare `gpk install` would pick.
	for i := range m.searchResults {
		entries := m.searchResults[i].entries
		sort.Slice(entries, func(a, b int) bool {
			if x, y := manager.PreferRank(entries[a].Source), manager.PreferRank(entries[b].Source); x != y {
				return x < y
			}
			return compareVersions(entries[a].Version, entries[b].Version) > 0
		})
	}

	sort.Slice(m.searchResults, func(i, j int) bool {
		a, b := m.searchResults[i], m.searchResults[j]
		if x, y := manager.SystemRank(a.entries[0].Source), manager.SystemRank(b.entries[0].Source); x != y {
			return x < y
		}
		return a.name < b.name
	})

	// Reorder groups by tier relevance to the current query. Runs after the
	// per-group sort so the description tier reads the leading entry.
	m.searchResults = rankGroupsByName(m.searchResults, m.searchInput.Value())
}

func (m *Model) handleSearchKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := normalizeHotkey(msg.String())

	if m.searchInput.Focused() {
		switch key {
		case "esc":
			m.view = viewList
			m.searchInput.Blur()
			return m, nil
		case "enter":
			return m, m.executeSearch()
		default:
			var cmd tea.Cmd
			m.searchInput, cmd = m.searchInput.Update(msg)
			return m, cmd
		}
	}

	rows := m.searchRowCount()
	switch key {
	case "/":
		m.searchInput.Focus()
		m.searchInput.CursorEnd()
		return m, textinput.Blink
	case "esc", "q":
		m.view = viewList
		m.searchInput.Blur()
		return m, nil
	case "j", "down":
		if m.searchCursor < rows-1 {
			m.searchCursor++
		}
	case "k", "up":
		if m.searchCursor > 0 {
			m.searchCursor--
		}
	case "g", "home":
		m.searchCursor = 0
	case "G", "end":
		if rows > 0 {
			m.searchCursor = rows - 1
		}
	case "enter", "right", "l":
		m.toggleOrSelectSearch()
	case "left", "h":
		m.collapseSearchGroup()
	case "i":
		return m, m.installFromSearch()
	}
	return m, nil
}

func (m *Model) searchRowCount() int {
	count := 0
	for _, g := range m.searchResults {
		count++
		if g.expanded {
			count += len(g.entries)
		}
	}
	return count
}

func (m *Model) searchRowAt(row int) (groupIdx, entryIdx int) {
	pos := 0
	for gi, g := range m.searchResults {
		if pos == row {
			return gi, -1
		}
		pos++
		if g.expanded {
			for ei := range g.entries {
				if pos == row {
					return gi, ei
				}
				pos++
			}
		}
	}
	return -1, -1
}

func (m *Model) toggleOrSelectSearch() {
	gi, ei := m.searchRowAt(m.searchCursor)
	if gi < 0 {
		return
	}
	if ei == -1 {
		m.searchResults[gi].expanded = !m.searchResults[gi].expanded
	}
}

func (m *Model) collapseSearchGroup() {
	gi, _ := m.searchRowAt(m.searchCursor)
	if gi >= 0 && m.searchResults[gi].expanded {
		m.searchResults[gi].expanded = false
		pos := 0
		for i := 0; i < gi; i++ {
			pos++
			if m.searchResults[i].expanded {
				pos += len(m.searchResults[i].entries)
			}
		}
		m.searchCursor = pos
	}
}

func (m *Model) installFromSearch() tea.Cmd {
	if m.installInFlight || m.upgradeInFlight || m.removeInFlight {
		m.statusMsg = "operation already in progress"
		return nil
	}

	gi, ei := m.searchRowAt(m.searchCursor)
	if gi < 0 {
		return nil
	}

	var pkg model.Package
	if ei >= 0 {
		pkg = m.searchResults[gi].entries[ei]
	} else {
		if len(m.searchResults[gi].entries) == 0 {
			return nil
		}
		pkg = m.searchResults[gi].entries[0]
	}

	mgr := manager.BySource(pkg.Source)
	if mgr == nil {
		m.statusMsg = fmt.Sprintf("manager not found for %s", pkg.Source)
		return nil
	}

	installer, ok := mgr.(manager.Installer)
	if !ok {
		m.statusMsg = "this manager does not support installing packages"
		return nil
	}

	cmd := installCmdFor(mgr, installer, pkg.Name)
	if cmd == nil {
		m.statusMsg = fmt.Sprintf("%s returned no install command for %q", mgr.Name(), pkg.Name)
		return nil
	}
	cmdStr := strings.Join(cmd.Args, " ")
	m.pendingUpgrade = &upgradeRequest{
		pkg:        pkg,
		cmd:        cmd,
		cmdStr:     cmdStr,
		privileged: isPrivilegedSource(pkg.Source),
		opLabel:    "install",
	}
	return m.openConfirm(ModalConfirmUpgrade, usesSudo(cmd))
}

// searchWindow returns the first visible result row and how many fit.
func (m Model) searchWindow() (start, height int) {
	height = max(m.height-14, 5)
	return keepVisible(m.searchScroll, m.searchCursor, height), height
}

// keepVisible moves a window of height rows, starting at scroll, just far
// enough to show cursor.
func keepVisible(scroll, cursor, height int) int {
	return max(min(scroll, cursor), cursor-height+1, 0)
}

func (m Model) renderSearchView() string {
	w := m.width

	// As wide as the list; its border(2) + padding(4) are 6 cols of
	// chrome, so the inner content area is outerMaxW - 6.
	outerMaxW := w - 6
	if outerMaxW < 40 {
		outerMaxW = 40
	}
	if outerMaxW > 120 {
		outerMaxW = 120
	}
	usable := outerMaxW - 6

	var body strings.Builder
	body.WriteString(m.searchInput.View())
	body.WriteString("\n")

	if m.searchActive {
		body.WriteString("\n")
		body.WriteString(m.spinner.View())
		if m.searchPending > 0 {
			body.WriteString(StyleDim.Render(fmt.Sprintf(" searching %d managers...", m.searchPending)))
		}
		body.WriteString("\n")
	}

	if len(m.searchResults) == 0 {
		if !m.searchActive && !m.searchInput.Focused() {
			body.WriteString("\n")
			body.WriteString(StyleDim.Render(fmt.Sprintf("no manager here has “%s”", strings.TrimSpace(m.searchInput.Value()))))
		}
		return m.composeSearchBlock(m.wrapSearchPanel(body.String(), usable))
	}

	body.WriteString("\n")

	colName, colVer := columnWidths(usable,
		func(i int) string { return m.searchResults[i].name },
		func(i int) string { return m.searchResults[i].entries[0].Version }, len(m.searchResults))
	colBadge := badgeWidth + 2
	colDesc := usable - colName - colVer - colBadge

	header := padCell(StyleTableHeader.Render("PACKAGE"), colName) +
		padCell(StyleTableHeader.Render("VERSION"), colVer) +
		padCell(StyleTableHeader.Render("MANAGER"), colBadge) +
		StyleTableHeader.Render("DESCRIPTION")
	body.WriteString(header)
	body.WriteString("\n")
	body.WriteString(StyleDim.Render(strings.Repeat("─", usable)))
	body.WriteString("\n")

	installed := make(map[string]bool)
	for _, p := range m.allPkgs {
		installed[p.Name+":"+string(p.Source)] = true
	}

	start, listHeight := m.searchWindow()

	drawRow := func(marker, name string, p model.Package, chosen bool) {
		nameStyle, rest, last := StyleNormal, StyleDim, p.Description
		if installed[p.Name+":"+string(p.Source)] {
			nameStyle, last = StyleDim, "✓ installed"
		}
		if chosen {
			nameStyle, rest = StyleSelected, StyleSelected
		}
		body.WriteString(padCell(nameStyle.Render(marker+truncate(name, colName-1-lipgloss.Width(marker))), colName) +
			padCell(rest.Render(truncate(p.Version, colVer-2)), colVer) +
			padCell(renderFixedBadge(p.Source), colBadge) +
			rest.Render(truncate(last, colDesc)) + "\n")
	}
	row := 0
	visible := func() bool { row++; return row > start && row <= start+listHeight }
	for _, g := range m.searchResults {
		marker := "  "
		switch {
		case g.expanded:
			marker = "▾ "
		case len(g.entries) > 1:
			marker = "▸ "
		}
		if visible() {
			drawRow(marker, g.name, g.entries[0], row-1 == m.searchCursor)
		}
		if !g.expanded {
			continue
		}
		for i, entry := range g.entries {
			marker = "  ├─ "
			if i == len(g.entries)-1 {
				marker = "  └─ "
			}
			if visible() {
				drawRow(marker, entry.Name, entry, row-1 == m.searchCursor)
			}
		}
	}

	totalRows := m.searchRowCount()
	if totalRows > listHeight {
		pct := (m.searchCursor + 1) * 100 / totalRows
		body.WriteString(StyleDim.Render(fmt.Sprintf("%d/%d (%d%%)", m.searchCursor+1, totalRows, pct)))
		body.WriteString("\n")
	}

	return m.composeSearchBlock(m.wrapSearchPanel(body.String(), usable))
}

// wrapSearchPanel wraps the raw search body in a bordered rounded panel
// matching the detail view's outer panel, then horizontally centers the
// panel within the terminal width. innerW is the body text-width budget;
// lipgloss's Width() sets the box size INCLUDING horizontal padding, so we
// add 4 for the 2-col padding on each side. If we set Width(innerW)
// directly, lipgloss wraps body lines at innerW-4, which breaks the table
// layout (long descriptions wrap into the next row, pushing content down).
func (m Model) wrapSearchPanel(body string, innerW int) string {
	w := m.width
	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorSubtext).
		Padding(1, 2).
		Width(innerW + 4).
		Render(body)

	panelWidth := lipgloss.Width(panel)
	centerPad := (w - panelWidth) / 2
	if centerPad < 0 {
		centerPad = 0
	}
	pad := strings.Repeat(" ", centerPad)

	lines := strings.Split(panel, "\n")
	var out strings.Builder
	for i, line := range lines {
		out.WriteString(pad)
		out.WriteString(line)
		if i < len(lines)-1 {
			out.WriteString("\n")
		}
	}
	return out.String()
}

// composeSearchBlock wraps the horizontally-centered search content with a
// centered title at the top and centered keybind bar at the bottom, then
// vertically centers the whole block in the terminal to match the detail view.
func (m Model) composeSearchBlock(content string) string {
	w, h := m.width, m.height

	title := StyleTitle.Render("GlazePKG")
	if m.updateBanner != "" {
		title += "  " + StyleUpdateBanner.Render(m.updateBanner)
	}
	title = lipgloss.PlaceHorizontal(w, lipgloss.Center, title)

	block := lipgloss.JoinVertical(lipgloss.Left, title, "", content, m.centeredFooter())
	topFill := (h - lipgloss.Height(block)) / 2
	if topFill < 0 {
		topFill = 0
	}

	var out strings.Builder
	if topFill > 0 {
		out.WriteString(strings.Repeat("\n", topFill))
	}
	out.WriteString(block)
	return out.String()
}

func compareVersions(a, b string) int {
	partsA := strings.FieldsFunc(a, func(r rune) bool { return r == '.' || r == '-' || r == '_' })
	partsB := strings.FieldsFunc(b, func(r rune) bool { return r == '.' || r == '-' || r == '_' })

	maxLen := len(partsA)
	if len(partsB) > maxLen {
		maxLen = len(partsB)
	}

	for i := 0; i < maxLen; i++ {
		var pa, pb string
		if i < len(partsA) {
			pa = partsA[i]
		}
		if i < len(partsB) {
			pb = partsB[i]
		}

		na, okA := parseVersionNum(pa)
		nb, okB := parseVersionNum(pb)
		if okA && okB {
			if na != nb {
				return na - nb
			}
			continue
		}

		if pa != pb {
			if pa < pb {
				return -1
			}
			return 1
		}
	}
	return 0
}

func parseVersionNum(s string) (int, bool) {
	if s == "" {
		return 0, true
	}
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}
