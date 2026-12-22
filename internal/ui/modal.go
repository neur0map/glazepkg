package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/neur0map/glazepkg/internal/config"
)

// ModalType identifies which modal is currently open. ModalNone means no modal.
type ModalType int

const (
	// ModalNone indicates no modal is currently open.
	ModalNone ModalType = iota
	// ModalHelp shows the keybindings reference.
	ModalHelp
	// ModalExport is the format-picker (Text / JSON) for exporting the package list.
	ModalExport
	// ModalDeps shows the dependency list of the currently-selected package.
	ModalDeps
	// ModalPkgHelp shows the output of `<pkg> --help` for the current package.
	ModalPkgHelp
	// ModalTheme is the theme picker with live preview.
	ModalTheme
	// ModalConfirmUpgrade confirms an upgrade action, optionally capturing sudo password.
	ModalConfirmUpgrade
	// ModalConfirmRemove confirms a remove action, optionally with deps selector + sudo password.
	ModalConfirmRemove
	// ModalConfirmBatch confirms a batch operation on multi-selected packages.
	ModalConfirmBatch
	// ModalQueue lists pending queued operations and allows cancelling them.
	ModalQueue
)

// ModalFrameOpts is the structural input for every modal. Pure string I/O.
type ModalFrameOpts struct {
	Title  string
	Body   string
	Footer string
	Width  int
}

// ModalFrame produces a self-contained bordered rectangle. It owns all border
// drawing; do NOT wrap its output in StyleOverlay (or any other style that
// also draws a border — you would get doubling).
func ModalFrame(opts ModalFrameOpts) string {
	bodyLines := strings.Split(opts.Body, "\n")

	inner := opts.Width
	if inner == 0 {
		// auto-fit: inner width is max of body/title/footer visible widths.
		// Use lipgloss.Width throughout (rune-aware + strips ANSI) — never len().
		for _, line := range bodyLines {
			if w := lipgloss.Width(line); w > inner {
				inner = w
			}
		}
		if w := lipgloss.Width(opts.Title) + 2; w > inner {
			inner = w
		}
		if w := lipgloss.Width(opts.Footer); w > inner {
			inner = w
		}
	}
	inner += 2 // minimum 2-space padding on each side

	border := lipgloss.NewStyle().Foreground(ColorSurface)

	var b strings.Builder

	b.WriteString(border.Render("╭"))
	if opts.Title != "" {
		title := " " + opts.Title + " "
		titleW := lipgloss.Width(title)
		leftFill := (inner - titleW) / 2
		rightFill := inner - titleW - leftFill
		b.WriteString(border.Render(strings.Repeat("─", leftFill)))
		b.WriteString(lipgloss.NewStyle().Foreground(ColorBlue).Bold(true).Render(title))
		b.WriteString(border.Render(strings.Repeat("─", rightFill)))
	} else {
		b.WriteString(border.Render(strings.Repeat("─", inner)))
	}
	b.WriteString(border.Render("╮"))
	b.WriteString("\n")

	for _, line := range bodyLines {
		b.WriteString(border.Render("│"))
		b.WriteString(" ")
		b.WriteString(line)
		pad := inner - 1 - lipgloss.Width(line)
		if pad < 0 {
			pad = 0
		}
		b.WriteString(strings.Repeat(" ", pad))
		b.WriteString(border.Render("│"))
		b.WriteString("\n")
	}

	if opts.Footer != "" {
		b.WriteString(border.Render("├"))
		b.WriteString(border.Render(strings.Repeat("─", inner)))
		b.WriteString(border.Render("┤"))
		b.WriteString("\n")

		b.WriteString(border.Render("│"))
		b.WriteString(" ")
		b.WriteString(StyleDim.Render(opts.Footer))
		pad := inner - 1 - lipgloss.Width(opts.Footer)
		if pad < 0 {
			pad = 0
		}
		b.WriteString(strings.Repeat(" ", pad))
		b.WriteString(border.Render("│"))
		b.WriteString("\n")
	}

	b.WriteString(border.Render("╰"))
	b.WriteString(border.Render(strings.Repeat("─", inner)))
	b.WriteString(border.Render("╯"))

	return b.String()
}

// stripAnsi strips ANSI escape sequences from s. Small state machine that
// handles the CSI sequences lipgloss emits. Returns a plain-text string.
func stripAnsi(s string) string {
	var b strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			i += 2
			for i < len(s) {
				c := s[i]
				i++
				if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
					break
				}
			}
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

// Overlay composites top over base: base is flat-dimmed, top is centered.
func Overlay(base, top string, width, height int) string {
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	return overlay(base, top, width, height, func(line string) string { return dim.Render(stripAnsi(line)) })
}

func overlay(base, top string, width, height int, behind func(string) string) string {
	lines := strings.Split(base, "\n")
	if len(lines) > height {
		lines = lines[len(lines)-height:] // as Bubble Tea shows a tall frame
	}
	for len(lines) < height {
		lines = append(lines, "")
	}
	for i, line := range lines {
		if pad := width - lipgloss.Width(line); pad > 0 {
			line += strings.Repeat(" ", pad)
		}
		lines[i] = behind(line)
	}

	topLines := strings.Split(top, "\n")
	startX := max((width-lipgloss.Width(top))/2, 0)
	startY := max((height-len(topLines))/2, 0)
	for i, topLine := range topLines {
		row := startY + i
		if row >= len(lines) {
			break
		}
		// Cut to the width so an oversized modal doesn't break the terminal.
		topLine = ansi.Truncate(topLine, width, "")
		endX := startX + lipgloss.Width(topLine)
		lines[row] = ansi.Cut(lines[row], 0, startX) + topLine + ansi.Cut(lines[row], endX, width)
	}
	return strings.Join(lines, "\n")
}

// clipModalByAnim returns a vertically-clipped view of box, revealing
// int(anim * rowCount) rows centered on the middle row. Used by the
// scale-from-center spring animation.
//
// Clamps:
//   - anim <= 0: returns the single middle row (never empty — callers rely on
//     at least one row being present for their layout).
//   - anim >= 1: returns the full box unclipped (allows spring overshoot past
//     1.0 without growing beyond the natural modal height).
func clipModalByAnim(box string, anim float64) string {
	rows := strings.Split(box, "\n")
	n := len(rows)
	if anim <= 0 {
		return rows[n/2]
	}
	if anim >= 1 {
		return box
	}
	reveal := int(float64(n)*anim + 0.5)
	if reveal < 1 {
		reveal = 1
	}
	top := n/2 - reveal/2
	bottom := top + reveal
	if top < 0 {
		top = 0
	}
	if bottom > n {
		bottom = n
	}
	return strings.Join(rows[top:bottom], "\n")
}

// openModal starts the entrance animation for t.
func (m *Model) openModal(t ModalType) tea.Cmd {
	m.modal = t
	m.modalAnim = 0
	m.modalAnimVel = 0
	m.modalOpening = true
	m.modalSpring = newModalSpring()
	return modalAnimTick()
}

// closeModal starts the exit animation. Any per-modal cleanup that depends on
// close reason must have happened BEFORE this is called.
func (m *Model) closeModal() tea.Cmd {
	m.modalOpening = false
	return modalAnimTick()
}

// resetTransientModalState clears per-modal scrolls, cursors, focus indices,
// and the password buffer. Does NOT perform close-reason-dependent actions.
func (m *Model) resetTransientModalState() {
	m.depsCursor = 0
	m.depsScroll = 0
	m.pkgHelpScroll = 0
	m.exportCursor = 0
	m.confirmFocus = focusPassword
	m.batchScroll = 0
	m.queueCursor = 0
	m.passwordInput.SetValue("")
	m.passwordInput.Blur()
}

// handleModalKey is the central key dispatcher for any open modal.
func (m *Model) handleModalKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.modal {
	case ModalHelp:
		return handleHelpModalKey(m, msg)
	case ModalExport:
		return handleExportModalKey(m, msg)
	case ModalDeps:
		return handleDepsModalKey(m, msg)
	case ModalPkgHelp:
		return handlePkgHelpModalKey(m, msg)
	case ModalTheme:
		return handleThemeModalKey(m, msg)
	case ModalConfirmUpgrade:
		return handleUpgradeConfirmModalKey(m, msg)
	case ModalConfirmRemove:
		return handleRemoveConfirmModalKey(m, msg)
	case ModalConfirmBatch:
		return handleBatchConfirmModalKey(m, msg)
	case ModalQueue:
		return handleQueueModalKey(m, msg)
	}
	return m, nil
}

// renderModal composites the current modal over base.
func (m *Model) renderModal(base string) string {
	if m.modal == ModalNone {
		return base
	}
	clipped := clipModalByAnim(m.modalBox(), m.modalAnim)
	if m.modal == ModalTheme { // the colours behind it are the preview
		return overlay(base, clipped, m.width, m.height, func(line string) string { return line })
	}
	return Overlay(base, clipped, m.width, m.height)
}

// modalBox returns the current modal, framed and at full size.
func (m *Model) modalBox() string {
	var opts ModalFrameOpts
	switch m.modal {
	case ModalHelp:
		opts = renderHelpModalBody(m)
	case ModalExport:
		opts = renderExportModalBody(m)
	case ModalDeps:
		opts = renderDepsModalBody(m)
	case ModalPkgHelp:
		opts = renderPkgHelpModalBody(m)
	case ModalTheme:
		opts = renderThemeModalBody(m)
	case ModalConfirmUpgrade:
		opts = renderUpgradeConfirmModalBody(m)
	case ModalConfirmRemove:
		opts = renderRemoveConfirmModalBody(m)
	case ModalConfirmBatch:
		opts = renderBatchConfirmModalBody(m)
	case ModalQueue:
		opts = renderQueueModalBody(m)
	}
	return ModalFrame(opts)
}

// --- Per-modal stubs (filled in during per-modal migration tasks). ---

func handleHelpModalKey(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// any key closes (matches current app.go:910-913 behavior)
	return m, m.closeModal()
}
func renderHelpModalBody(m *Model) ModalFrameOpts {
	return ModalFrameOpts{
		Title:  "HELP",
		Body:   helpBody(),
		Footer: "any key close",
	}
}

func handleExportModalKey(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := normalizeHotkey(msg.String())
	switch key {
	case "esc", "q":
		return m, m.closeModal()
	case "j", "down":
		if m.exportCursor < len(exportFormats)-1 {
			m.exportCursor++
		}
	case "k", "up":
		if m.exportCursor > 0 {
			m.exportCursor--
		}
	case "enter":
		return m, tea.Batch(m.closeModal(), doExport(m.allPkgs, m.exportCursor))
	}
	return m, nil
}
func renderExportModalBody(m *Model) ModalFrameOpts {
	return ModalFrameOpts{
		Title:  "EXPORT PACKAGES",
		Body:   exportBody(m),
		Footer: "↑↓ pick · enter export · esc cancel",
	}
}

func handleDepsModalKey(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := normalizeHotkey(msg.String())
	total := len(m.detailPkg.DependsOn) + len(m.detailPkg.RequiredBy)
	switch key {
	case "esc", "q", "d":
		return m, m.closeModal()
	case "j", "down":
		if m.depsCursor < total-1 {
			m.depsCursor++
		}
	case "k", "up":
		if m.depsCursor > 0 {
			m.depsCursor--
		}
	case "g", "home":
		m.depsCursor = 0
	case "G", "end":
		if total > 0 {
			m.depsCursor = total - 1
		}
	case "enter":
		name := m.selectedDepName()
		if name == "" {
			return m, nil
		}
		if pkg, ok := m.findPackageByName(name); ok {
			m.detailPkg = pkg
			return m, m.closeModal()
		}
		m.statusMsg = name + " is not a separately tracked package"
	}
	return m, nil
}
func renderDepsModalBody(m *Model) ModalFrameOpts {
	title := "DEPENDENCIES"
	if m.detailPkg.Name != "" {
		title = "DEPENDENCIES — " + m.detailPkg.Name
	}
	footer := "↑↓ navigate · esc close"
	if _, ok := m.findPackageByName(m.selectedDepName()); ok {
		footer = "↑↓ navigate · enter open · esc close"
	}
	return ModalFrameOpts{
		Title:  title,
		Body:   depsBody(m),
		Footer: footer,
	}
}

func handlePkgHelpModalKey(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := normalizeHotkey(msg.String())
	// Must match pkgHelpBody's visibleLines (including its min-5 floor)
	// so the final lines of `<pkg> --help` output are actually reachable,
	// even on very small terminals where m.height - 10 would underflow.
	visible := m.height - 10
	if visible < 5 {
		visible = 5
	}
	maxScroll := len(m.pkgHelpLines) - visible
	if maxScroll < 0 {
		maxScroll = 0
	}
	switch key {
	case "esc", "q", "h":
		return m, m.closeModal()
	case "j", "down":
		if m.pkgHelpScroll < maxScroll {
			m.pkgHelpScroll++
		}
	case "k", "up":
		if m.pkgHelpScroll > 0 {
			m.pkgHelpScroll--
		}
	case "ctrl+d", "pgdown":
		m.pkgHelpScroll += m.height / 2
		if m.pkgHelpScroll > maxScroll {
			m.pkgHelpScroll = maxScroll
		}
	case "ctrl+u", "pgup":
		m.pkgHelpScroll -= m.height / 2
		if m.pkgHelpScroll < 0 {
			m.pkgHelpScroll = 0
		}
	case "g", "home":
		m.pkgHelpScroll = 0
	case "G", "end":
		m.pkgHelpScroll = maxScroll
	}
	return m, nil
}
func renderPkgHelpModalBody(m *Model) ModalFrameOpts {
	title := "PACKAGE HELP"
	if m.detailPkg.Name != "" {
		if m.pkgHelpIsMan {
			title = "MAN " + strings.ToUpper(m.detailPkg.Name)
		} else {
			title = strings.ToUpper(m.detailPkg.Name) + " --HELP"
		}
	}
	return ModalFrameOpts{
		Title:  title,
		Body:   pkgHelpBody(m),
		Footer: "↑↓ scroll · esc close",
	}
}

func handleThemeModalKey(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := normalizeHotkey(msg.String())
	switch key {
	case "esc", "q":
		// CRITICAL: revert BEFORE closeModal so the exit animation plays with
		// the reverted theme, not the previewed one.
		ApplyTheme(config.ResolveTheme(m.prevThemeID))
		m.refreshInputStyles()
		return m, m.closeModal()
	case "j", "down":
		if m.themeCursor < len(m.themeList)-1 {
			m.themeCursor++
			ApplyTheme(m.themeList[m.themeCursor])
			m.refreshInputStyles()
		}
	case "k", "up":
		if m.themeCursor > 0 {
			m.themeCursor--
			ApplyTheme(m.themeList[m.themeCursor])
			m.refreshInputStyles()
		}
	case "enter":
		selected := m.themeList[m.themeCursor]
		ApplyTheme(selected)
		m.refreshInputStyles()
		m.appConfig.Appearance.Theme = selected.ID
		_ = config.Save(m.appConfig)
		return m, m.closeModal()
	}
	return m, nil
}
func renderThemeModalBody(m *Model) ModalFrameOpts {
	return ModalFrameOpts{
		Title:  "THEME",
		Body:   themeBody(m),
		Footer: "↑↓ preview · enter apply · esc revert",
	}
}

// handleConfirmKey runs the password, Yes and No stops every confirm window has.
func (m *Model) handleConfirmKey(msg tea.KeyMsg, run func() tea.Cmd, cancel func()) (tea.Model, tea.Cmd) {
	key := normalizeHotkey(msg.String())
	typing := m.askPassword && m.confirmFocus == focusPassword
	focus := func(f int) (tea.Model, tea.Cmd) {
		m.confirmFocus = f
		if f == focusPassword {
			return m, m.passwordInput.Focus()
		}
		m.passwordInput.Blur()
		return m, nil
	}

	switch {
	case key == "esc", key == "enter" && m.confirmFocus == focusNo, !typing && key == "n":
		cancel()
		return m, m.closeModal()
	case key == "enter", !typing && key == "y":
		if m.askPassword && m.passwordInput.Value() == "" {
			return focus(focusPassword)
		}
		return m, tea.Batch(m.closeModal(), run())
	case key == "tab", !typing && (key == "right" || key == "l"):
		if m.confirmFocus == focusYes {
			return focus(focusNo)
		}
		return focus(focusYes)
	case key == "shift+tab", !typing && (key == "left" || key == "h"):
		if m.confirmFocus == focusYes && m.askPassword {
			return focus(focusPassword)
		}
		return focus(focusYes)
	case typing:
		var cmd tea.Cmd
		m.passwordInput, cmd = m.passwordInput.Update(msg)
		return m, cmd
	}
	return m, nil
}

func handleUpgradeConfirmModalKey(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	return m.handleConfirmKey(msg, m.executePendingUpgrade, m.cancelUpgradeConfirm)
}
func renderUpgradeConfirmModalBody(m *Model) ModalFrameOpts {
	title := "CONFIRM UPGRADE"
	if m.pendingUpgrade != nil && m.pendingUpgrade.opLabel == "install" {
		title = "CONFIRM INSTALL"
	}
	return ModalFrameOpts{
		Title:  title,
		Body:   upgradeConfirmBody(m),
		Footer: "tab next · enter confirm · esc cancel",
	}
}

func handleRemoveConfirmModalKey(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.pendingRemove != nil && m.pendingRemove.deepCmd != nil {
		switch msg.String() { // no letters: they belong to the password
		case "up":
			m.removeMode = 0
			return m, nil
		case "down":
			m.removeMode = 1
			return m, nil
		}
	}
	return m.handleConfirmKey(msg, m.executeRemove, m.cancelRemoveConfirm)
}
func renderRemoveConfirmModalBody(m *Model) ModalFrameOpts {
	footer := "tab next · enter confirm · esc cancel"
	if m.pendingRemove != nil && m.pendingRemove.deepCmd != nil {
		footer = "↑↓ what to remove · " + footer
	}
	return ModalFrameOpts{
		Title:  "CONFIRM REMOVE",
		Body:   removeConfirmBody(m),
		Footer: footer,
	}
}

func handleBatchConfirmModalKey(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up":
		m.batchScroll = max(m.batchScroll-1, 0)
		return m, nil
	case "down":
		m.batchScroll++ // clamped during render by sliceScrollable
		return m, nil
	case "pgup":
		m.batchScroll = max(m.batchScroll-5, 0)
		return m, nil
	case "pgdown":
		m.batchScroll += 5
		return m, nil
	}
	return m.handleConfirmKey(msg, m.executeBatch, m.cancelBatchConfirm)
}
func renderBatchConfirmModalBody(m *Model) ModalFrameOpts {
	title := "CONFIRM BATCH"
	if m.pendingBatch != nil {
		title = "CONFIRM BATCH " + strings.ToUpper(m.pendingBatch.op)
	}
	return ModalFrameOpts{
		Title:  title,
		Body:   batchConfirmBody(m),
		Footer: "tab next · ↑↓ scroll · enter confirm · esc cancel",
	}
}

func handleQueueModalKey(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := normalizeHotkey(msg.String())
	switch key {
	case "esc", "q", "Q":
		return m, m.closeModal()
	case "j", "down":
		if m.queueCursor < len(m.opQueue)-1 {
			m.queueCursor++
		}
	case "k", "up":
		if m.queueCursor > 0 {
			m.queueCursor--
		}
	case "g", "home":
		m.queueCursor = 0
	case "G", "end":
		if len(m.opQueue) > 0 {
			m.queueCursor = len(m.opQueue) - 1
		}
	case "x", "d":
		m.cancelQueuedOp(m.queueCursor)
		if len(m.opQueue) == 0 {
			return m, m.closeModal()
		}
	}
	return m, nil
}

func renderQueueModalBody(m *Model) ModalFrameOpts {
	return ModalFrameOpts{
		Title:  "OPERATION QUEUE",
		Body:   queueBody(m),
		Footer: "↑↓ navigate · x cancel · esc close",
	}
}
