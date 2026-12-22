package ui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/harmonica"
	"github.com/charmbracelet/lipgloss"

	"github.com/neur0map/glazepkg/internal/config"
	"github.com/neur0map/glazepkg/internal/manager"
	"github.com/neur0map/glazepkg/internal/model"
	"github.com/neur0map/glazepkg/internal/snapshot"
	"github.com/neur0map/glazepkg/internal/updater"
)

type view int

const (
	viewList view = iota
	viewDetail
	viewDiff
	viewSearch
)

// Size filter thresholds (in bytes).
var sizeFilters = []struct {
	Label    string
	MinBytes int64
	MaxBytes int64
}{
	{"All", 0, 0},                      // no filter
	{"< 1 MB", 0, 1 << 20},             // 0 – 1 MB
	{"1–10 MB", 1 << 20, 10 << 20},     // 1 – 10 MB
	{"10–100 MB", 10 << 20, 100 << 20}, // 10 – 100 MB
	{"> 100 MB", 100 << 20, 0},         // 100 MB+
	{"Has updates", -1, -1},            // special: only packages with updates
}

type updateAvailableMsg struct {
	latest string
}

type scanDoneMsg struct {
	pkgs           []model.Package
	err            error
	fromCache      bool
	failedManagers []string // names of managers whose Scan() returned an error
}

// scanStartMsg announces how many managers will be scanned concurrently.
// Only emitted for live scans (cache hits skip straight to scanDoneMsg).
type scanStartMsg struct {
	total int
}

// scanManagerDoneMsg reports the result of a single manager's scan. One is
// emitted per available manager during a live scan. When all have arrived
// the Update handler synthesizes a scanDoneMsg to finalize.
type scanManagerDoneMsg struct {
	source model.Source
	pkgs   []model.Package
	err    error
}

// titleTickMsg advances the title typewriter animation by one character.
type titleTickMsg struct{}

// titleTick returns a command that fires titleTickMsg after the typewriter
// delay — tuned so the full "GlazePKG" reveals in ~300ms.
func titleTick() tea.Cmd {
	return tea.Tick(35*time.Millisecond, func(time.Time) tea.Msg {
		return titleTickMsg{}
	})
}

func newScanProgress() progress.Model {
	return progress.New(
		progress.WithGradient(string(ColorBlue), string(ColorCyan)),
		progress.WithoutPercentage(),
	)
}

type snapshotSavedMsg struct {
	path string
	err  error
}

type diffComputedMsg struct {
	diff  model.Diff
	since time.Time
	err   error
}

type detailLoadedMsg struct {
	pkg model.Package
	err error
}

type descriptionsDoneMsg struct {
	descs map[string]string
}

type updatesDoneMsg struct {
	updates map[string]string // key → latest version
}

type depsDoneMsg struct {
	deps map[string][]string // key → dependency list
}

type exportDoneMsg struct {
	path string
	err  error
}

type upgradeResultMsg struct {
	pkg     model.Package
	err     error
	opLabel string
}

type managerRescanMsg struct {
	source  model.Source
	pkgs    []model.Package
	updates map[string]string
	err     error
}

type pkgHelpMsg struct {
	lines []string
}

type manPageMsg struct {
	lines []string
}

type upgradeRequest struct {
	pkg        model.Package
	cmd        *exec.Cmd
	cmdStr     string
	privileged bool
	password   string
	opLabel    string // "upgrade" or "install"
}

type upgradeNotifClearMsg struct{}

type removeResultMsg struct {
	pkg model.Package
	err error
}

type removeRequest struct {
	pkg        model.Package
	cmd        *exec.Cmd
	cmdStr     string
	deepCmd    *exec.Cmd
	deepCmdStr string
	privileged bool
	password   string
}

// queuedOp is a confirmed upgrade or remove waiting for the in-flight
// operation to finish (issue #13).
type queuedOp struct {
	isRemove bool
	upgrade  upgradeRequest
	remove   removeRequest
}

func (o queuedOp) label() string {
	if o.isRemove {
		return "remove " + o.remove.pkg.Name
	}
	return o.upgrade.opLabel + " " + o.upgrade.pkg.Name
}

type removeNotifClearMsg struct{}

type searchResultMsg struct {
	source model.Source
	pkgs   []model.Package
	err    error
}

type searchDoneMsg struct{}

type installResultMsg struct {
	pkg model.Package
	err error
}

type installNotifClearMsg struct{}

type searchResultGroup struct {
	name     string
	entries  []model.Package
	expanded bool
}

type Model struct {
	width  int
	height int

	// State
	allPkgs      []model.Package
	filteredPkgs []model.Package
	tabs         []tabItem
	activeTab    int
	cursor       int
	scroll       int
	topScrollOff int
	botScrollOff int
	tableHeight  int // number of list elements displayed
	view         view
	scanning     bool
	statusMsg    string

	// Detail
	detailPkg   model.Package
	editingDesc bool
	descInput   textinput.Model
	userNotes   map[string]string

	// Diff
	diffScroll  int
	sizeUnknown int // packages the size filter left out
	currentDiff model.Diff
	diffSince   time.Time

	// Filter / Search
	filterInput textinput.Model
	filtering   bool
	sizeFilter  int // 0=all, cycles through sizeFilterLabels

	// Multi-select
	multiSelect     bool
	selections      map[string]bool
	batchScroll     int // scroll offset into the package list inside batch confirm
	pendingBatch    *batchConfirmState
	batchLog        []batchProgressMsg
	batchCurrentPkg string
	batchOps        []batchOp
	batchPassword   string
	batchOpLabel    string
	batchCtx        context.Context

	// Modal subsystem — see internal/ui/modal.go.
	modal        ModalType
	modalAnim    float64
	modalAnimVel float64
	modalOpening bool
	modalSpring  harmonica.Spring

	// Overlays
	exportCursor     int
	depsCursor       int
	depsScroll       int
	pkgHelpLines     []string
	pkgHelpScroll    int
	pkgHelpIsMan     bool
	opQueue          []queuedOp
	queueCursor      int
	confirmFocus     int  // focusPassword, focusYes or focusNo
	askPassword      bool // the confirm window has a password field
	pendingUpgrade   *upgradeRequest
	passwordInput    textinput.Model
	upgradeInFlight  bool
	upgradingPkgName string
	upgradeCancel    context.CancelFunc
	upgradeNotifMsg  string
	upgradeNotifErr  bool

	// Remove
	removeMode      int // 0 = package only, 1 = package + deps
	pendingRemove   *removeRequest
	removeInFlight  bool
	removingPkgName string
	removeCancel    context.CancelFunc
	removeNotifMsg  string
	removeNotifErr  bool

	// Search + Install
	searchInput     textinput.Model
	searchActive    bool
	searchPending   int
	searchResults   []searchResultGroup
	searchCursor    int
	searchScroll    int
	searchFailed    []string // managers that gave an error
	installInFlight bool
	installCancel   context.CancelFunc
	installNotifMsg string
	installNotifErr bool

	// Descriptions
	loadingDescs bool
	descCache    *manager.DescriptionCache

	// Updates
	loadingUpdates bool
	updateCache    *manager.UpdateCache

	// Dependencies
	loadingDeps bool
	depsCache   *manager.DepsCache

	// Update banner
	version      string
	updateBanner string

	// Theme picker
	themeCursor int
	themeList   []config.Theme
	prevThemeID string // for reverting on Esc
	appConfig   config.Config

	// Spinner
	spinner spinner.Model

	// Scan progress — populated while a live scan is in flight. Reset to
	// zero when the scan ends (cache hits skip the progress bar entirely).
	progress       progress.Model
	scanTotal      int
	scanCompleted  int
	scanAccum      []model.Package
	scanCurrentMgr string
	scanFailed     []string // sources whose Scan() errored during the current pass

	// Title intro animation. `titleReveal` is the number of characters of
	// "GlazePKG" currently visible; tea.Tick increments it on mount until
	// the full title is shown, then stops.
	titleReveal int
}

func NewModel(version string) Model {
	// Load config and apply theme before building styles
	cfg := config.Load()
	theme := config.ResolveTheme(cfg.Appearance.Theme)
	ApplyTheme(theme)

	ti := textinput.New()
	ti.Placeholder = "fuzzy search..."
	ti.CharLimit = 64
	ti.Prompt = "/ "
	ti.PromptStyle = StyleFilterPrompt
	ti.TextStyle = StyleFilterText

	di := textinput.New()
	di.Placeholder = "enter description..."
	di.CharLimit = 200
	di.Prompt = "Description: "
	di.PromptStyle = StyleDetailKey
	di.TextStyle = StyleDetailVal

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(ColorBlue)

	pi := textinput.New()
	pi.Placeholder = "password"
	pi.CharLimit = 128
	pi.Prompt = "  Password: "
	pi.PromptStyle = StyleDim
	pi.TextStyle = StyleNormal
	pi.EchoMode = textinput.EchoPassword
	pi.EchoCharacter = '•'

	si := textinput.New()
	si.Placeholder = "search packages..."
	si.CharLimit = 64
	si.Prompt = "search: "
	si.PromptStyle = lipgloss.NewStyle().Foreground(ColorCyan)
	si.TextStyle = StyleNormal

	pr := newScanProgress()

	return Model{
		appConfig:     cfg,
		spinner:       sp,
		searchInput:   si,
		filterInput:   ti,
		descInput:     di,
		passwordInput: pi,
		progress:      pr,
		view:          viewList,
		scanning:      true,
		descCache:     manager.NewDescriptionCache(),
		updateCache:   manager.NewUpdateCache(),
		depsCache:     manager.NewDepsCache(),
		userNotes:     snapshot.LoadNotes(),
		version:       version,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, loadOrScan, checkForUpdate(m.version), titleTick(), m.enableMouse())
}

func checkForUpdate(currentVersion string) tea.Cmd {
	return func() tea.Msg {
		if currentVersion == "dev" {
			return nil
		}
		latest, err := updater.LatestVersion()
		if err != nil || latest == currentVersion {
			return nil
		}
		return updateAvailableMsg{latest: latest}
	}
}

// loadOrScan tries the scan cache first; if fresh, returns a cached scanDoneMsg
// instantly. Otherwise it falls through to the live concurrent scan path.
func loadOrScan() tea.Msg {
	if cached := manager.LoadScanCache(); cached != nil {
		return scanDoneMsg{pkgs: cached, fromCache: true}
	}
	return scanStartMsg{total: availableManagerCount()}
}

// availableManagerCount returns how many managers will actually run during
// a live scan, used to size the progress bar.
func availableManagerCount() int {
	n := 0
	for _, mgr := range manager.Enabled() {
		if mgr.Available() {
			n++
		}
	}
	return n
}

// scanManagerCmds returns one command per available manager. Each command
// runs the manager's Scan and emits a scanManagerDoneMsg when finished, so
// the UI can update progress as results arrive.
func scanManagerCmds() []tea.Cmd {
	var cmds []tea.Cmd
	for _, mgr := range manager.Enabled() {
		if !mgr.Available() {
			continue
		}
		m := mgr
		cmds = append(cmds, func() tea.Msg {
			pkgs, err := m.Scan()
			return scanManagerDoneMsg{source: m.Name(), pkgs: pkgs, err: err}
		})
	}
	return cmds
}

// forceRescan always does a live scan, ignoring cache.
func forceRescan() tea.Msg {
	return scanStartMsg{total: availableManagerCount()}
}

func saveSnapshot(pkgs []model.Package) tea.Cmd {
	return func() tea.Msg {
		snap := snapshot.New(pkgs)
		path, err := snapshot.Save(snap)
		return snapshotSavedMsg{path: path, err: err}
	}
}

func computeDiff(pkgs []model.Package) tea.Cmd {
	return func() tea.Msg {
		prev, err := snapshot.Latest()
		if err != nil {
			return diffComputedMsg{err: err}
		}
		if prev == nil {
			return diffComputedMsg{err: fmt.Errorf("no previous snapshot")}
		}

		current := snapshot.New(pkgs)
		diff := model.ComputeDiff(prev, current)
		return diffComputedMsg{diff: diff, since: prev.Timestamp}
	}
}

func loadDetail(name string) tea.Cmd {
	return func() tea.Msg {
		pkg, err := manager.QueryDetail(name)
		return detailLoadedMsg{pkg: pkg, err: err}
	}
}

func fetchDescriptions(pkgs []model.Package, cache *manager.DescriptionCache, skipKeys map[string]string) tea.Cmd {
	return func() tea.Msg {
		// Filter out packages with user-edited descriptions
		var toFetch []model.Package
		for _, p := range pkgs {
			if _, skip := skipKeys[p.Key()]; !skip {
				toFetch = append(toFetch, p)
			}
		}
		mgrs := manager.Enabled()
		descs := manager.FetchDescriptions(mgrs, toFetch, cache)
		return descriptionsDoneMsg{descs: descs}
	}
}

func fetchPkgHelp(name string) tea.Cmd {
	return func() tea.Msg {
		lines := tryPkgHelp(name)
		return pkgHelpMsg{lines: lines}
	}
}

func tryPkgHelp(name string) []string {
	// Try common help flags in order
	flags := [][]string{
		{name, "--help"},
		{name, "-h"},
		{name, "help"},
	}
	for _, args := range flags {
		cmd := exec.Command(args[0], args[1:]...)
		// Many tools write help to stderr
		out, err := cmd.CombinedOutput()
		if len(out) > 0 {
			return parseHelpOutput(string(out))
		}
		_ = err
	}
	return []string{"No help available for " + name}
}

func fetchManPage(name string) tea.Cmd {
	return func() tea.Msg {
		return manPageMsg{lines: tryManPage(name)}
	}
}

func tryManPage(name string) []string {
	cmd := exec.Command("man", name)
	// GROFF_NO_SGR forces backspace overstrike instead of ANSI color codes,
	// which stripManOverstrike normalizes to plain text.
	cmd.Env = append(os.Environ(), "MANPAGER=cat", "PAGER=cat", "MANWIDTH=80", "GROFF_NO_SGR=1")
	out, err := cmd.Output()
	if err != nil || len(out) == 0 {
		return []string{"No man page available for " + name}
	}
	return parseHelpOutput(stripManOverstrike(string(out)))
}

// stripManOverstrike removes the char+backspace+char overstrike sequences man
// uses for bold and underline, keeping the visible character.
func stripManOverstrike(s string) string {
	runes := []rune(s)
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(runes); i++ {
		if i+1 < len(runes) && runes[i+1] == '\b' {
			i++
			continue
		}
		b.WriteRune(runes[i])
	}
	return b.String()
}

func manAvailable() bool {
	_, err := exec.LookPath("man")
	return err == nil
}

func parseHelpOutput(raw string) []string {
	var lines []string
	for _, line := range strings.Split(raw, "\n") {
		// Replace tabs with spaces for consistent rendering
		line = strings.ReplaceAll(line, "\t", "    ")
		lines = append(lines, line)
	}
	// Trim trailing empty lines
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	// Cap at 500 lines
	if len(lines) > 500 {
		lines = lines[:500]
		lines = append(lines, "... (truncated)")
	}
	return lines
}

func fetchDependencies(pkgs []model.Package, cache *manager.DepsCache) tea.Cmd {
	return func() tea.Msg {
		// Filter out packages that already have deps (e.g., populated during scan)
		var toFetch []model.Package
		for _, p := range pkgs {
			if len(p.DependsOn) == 0 {
				toFetch = append(toFetch, p)
			}
		}
		mgrs := manager.Enabled()
		deps := manager.FetchDependencies(mgrs, toFetch, cache)
		return depsDoneMsg{deps: deps}
	}
}

func fetchUpdates(pkgs []model.Package, cache *manager.UpdateCache) tea.Cmd {
	return func() tea.Msg {
		mgrs := manager.Enabled()
		updates := manager.FetchUpdates(mgrs, pkgs, cache)
		return updatesDoneMsg{updates: updates}
	}
}

func (m *Model) upgradeDetailPackage() tea.Cmd {
	pkg := m.detailPkg

	mgr := manager.BySource(pkg.Source)
	if mgr == nil {
		m.statusMsg = fmt.Sprintf("manager not found for %s", pkg.Source)
		return nil
	}
	if !mgr.Available() {
		m.statusMsg = fmt.Sprintf("%s is not available", pkg.Source)
		return nil
	}

	upgrader, ok := mgr.(manager.Upgrader)
	if !ok {
		m.statusMsg = manager.ErrUpgradeNotSupported.Error()
		return nil
	}

	cmd := upgradeCmdFor(mgr, upgrader, pkg.Name)
	cmdStr := strings.Join(cmd.Args, " ")
	req := &upgradeRequest{
		pkg:        pkg,
		cmd:        cmd,
		cmdStr:     cmdStr,
		privileged: isPrivilegedSource(pkg.Source),
		opLabel:    "upgrade",
	}

	m.pendingUpgrade = req
	return m.openConfirm(ModalConfirmUpgrade, usesSudo(cmd))
}

// activeTabSource returns the manager source of the active tab, or "" (ALL).
func (m *Model) activeTabSource() model.Source {
	if m.activeTab >= 0 && m.activeTab < len(m.tabs) {
		return model.Source(m.tabs[m.activeTab].Source)
	}
	return ""
}

// systemUpdate runs the active tab manager's whole-system update through the
// upgrade confirm flow (issue #20).
func (m *Model) systemUpdate() tea.Cmd {
	src := m.activeTabSource()
	if src == "" {
		m.statusMsg = "switch to a manager tab to run a system update"
		return nil
	}
	mgr := manager.BySource(src)
	if mgr == nil || !mgr.Available() {
		m.statusMsg = fmt.Sprintf("%s is not available", src)
		return nil
	}
	bulk, ok := mgr.(manager.BulkUpgrader)
	if !ok {
		m.statusMsg = fmt.Sprintf("%s has no bulk update", src)
		return nil
	}

	cmd := bulk.UpgradeAllCmd(true)
	req := &upgradeRequest{
		pkg:        model.Package{Name: "all " + string(src) + " packages", Source: src},
		cmd:        cmd,
		cmdStr:     strings.Join(cmd.Args, " "),
		privileged: isPrivilegedSource(src),
		opLabel:    "update",
	}
	m.pendingUpgrade = req
	return m.openConfirm(ModalConfirmUpgrade, usesSudo(cmd))
}

func (m *Model) rescanManager(source model.Source) tea.Cmd {
	cache := m.updateCache
	var keys []string
	for _, p := range m.allPkgs {
		if p.Source == source {
			keys = append(keys, p.Key())
		}
	}
	return func() tea.Msg {
		mgr := manager.BySource(source)
		if mgr == nil {
			return managerRescanMsg{source: source, err: fmt.Errorf("manager not found for %s", source)}
		}
		if !mgr.Available() {
			return managerRescanMsg{source: source, err: fmt.Errorf("%s is not available", source)}
		}
		pkgs, err := mgr.Scan()
		if err != nil {
			return managerRescanMsg{source: source, err: err}
		}
		if cache != nil {
			cache.Invalidate(keys)
		}
		updates := manager.FetchUpdates([]manager.Manager{mgr}, pkgs, cache)
		return managerRescanMsg{source: source, pkgs: pkgs, updates: updates}
	}
}

func doExport(pkgs []model.Package, format int) tea.Cmd {
	return func() tea.Msg {
		path, err := exportPackages(pkgs, format)
		return exportDoneMsg{path: path, err: err}
	}
}

func (m Model) calculateScroll() int {
	new_scroll := m.scroll

	if m.cursor-m.scroll >= m.botScrollOff {
		new_scroll = min(m.cursor-m.botScrollOff+1, len(m.filteredPkgs)-m.tableHeight)
	} else if m.cursor-m.scroll <= m.topScrollOff {
		new_scroll = max(0, m.cursor-m.topScrollOff)
	}

	new_scroll = min(new_scroll, len(m.filteredPkgs)-m.tableHeight)
	new_scroll = max(0, new_scroll)

	return new_scroll
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.update(msg)
	n, ok := next.(Model)
	if !ok {
		n = *next.(*Model)
	}
	n.fitTable()
	return n, cmd
}

// fitTable gives the package table every row the rest of the screen leaves.
// The rest changes with the width, the filter and running operations, so it is
// measured, not added up.
func (m *Model) fitTable() {
	if m.view != viewList || m.width == 0 || m.scanning {
		return
	}
	probe := *m
	probe.modal = ModalNone
	probe.tableHeight, probe.cursor, probe.scroll = 1, 0, 0
	probe.filteredPkgs = make([]model.Package, 2) // two in one row, for the counter
	h := max(m.height-(lipgloss.Height(probe.View())-1), minTableHeight)
	if h == m.tableHeight {
		return
	}
	m.tableHeight = h
	m.topScrollOff = max(h/2-4, 0)
	m.botScrollOff = min(h/2+4+h%2, h)
	m.scroll = m.calculateScroll()
}

const minTableHeight = 3

func (m Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case spinner.TickMsg:
		if m.scanning || m.loadingDescs || m.loadingUpdates || m.loadingDeps || m.upgradeInFlight || m.removeInFlight || m.searchActive {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}

	case modalAnimTickMsg:
		if m.modal == ModalNone {
			return m, nil
		}
		target := 1.0
		if !m.modalOpening {
			target = 0.0
		}
		m.modalAnim, m.modalAnimVel = m.modalSpring.Update(m.modalAnim, m.modalAnimVel, target)

		// Short-circuit close: as soon as the modal overshoots past 0, it's
		// visually gone. Stop the tick chain immediately — any further spring
		// oscillation around 0 is invisible and wastes CPU.
		if !m.modalOpening && m.modalAnim <= 0 {
			m.modal = ModalNone
			m.modalAnim = 0
			m.modalAnimVel = 0
			m.resetTransientModalState()
			return m, nil
		}

		// Short-circuit open: once the modal reaches full size, stop ticking.
		// clipModalByAnim clamps anim>=1 to the full box, so any continued
		// oscillation would be visually invisible but CPU-costly.
		if m.modalOpening && m.modalAnim >= 1.0 {
			m.modalAnim = 1.0
			return m, nil
		}

		return m, modalAnimTick()
	case upgradeResultMsg:
		m.upgradeInFlight = false
		m.upgradingPkgName = ""
		m.upgradeCancel = nil
		op := msg.opLabel
		if op == "" {
			op = "upgrade"
		}
		var rescan tea.Cmd
		if msg.err != nil {
			errMsg := truncateToWidth(msg.err.Error(), 120)
			m.upgradeNotifMsg = fmt.Sprintf("%s failed: %s", op, errMsg)
			m.upgradeNotifErr = true
		} else {
			m.upgradeNotifMsg = fmt.Sprintf("%s %s successfully", msg.pkg.Name, pastTense(op))
			m.upgradeNotifErr = false
			recordHistory(time.Now().UnixNano(), op, msg.pkg)
			if msg.pkg.Description != "" {
				m.descCache.Set(msg.pkg.Key(), msg.pkg.Description)
			}
			rescan = m.rescanManager(msg.pkg.Source)
		}
		delay := 5 * time.Second
		if m.upgradeNotifErr {
			delay = 8 * time.Second
		}
		clear := tea.Tick(delay, func(time.Time) tea.Msg { return upgradeNotifClearMsg{} })
		// Start the next queued op (if any) and still schedule this op's clear so a
		// mixed-type queue never leaves a stale banner on screen.
		return m, tea.Batch(rescan, m.startNextQueued(), clear)

	case upgradeNotifClearMsg:
		m.upgradeNotifMsg = ""
		m.batchLog = nil
		return m, nil

	case removeResultMsg:
		m.removeInFlight = false
		m.removingPkgName = ""
		m.removeCancel = nil
		var rescan tea.Cmd
		if msg.err != nil {
			errMsg := truncateToWidth(msg.err.Error(), 120)
			m.removeNotifMsg = fmt.Sprintf("remove failed: %s", errMsg)
			m.removeNotifErr = true
		} else {
			recordHistory(time.Now().UnixNano(), "remove", msg.pkg)
			m.removeNotifMsg = fmt.Sprintf("%s removed successfully", msg.pkg.Name)
			m.removeNotifErr = false
			if m.view == viewDetail && m.detailPkg.Key() == msg.pkg.Key() {
				m.view = viewList
			}
			rescan = m.rescanManager(msg.pkg.Source)
		}
		delay := 5 * time.Second
		if m.removeNotifErr {
			delay = 8 * time.Second
		}
		clear := tea.Tick(delay, func(time.Time) tea.Msg { return removeNotifClearMsg{} })
		return m, tea.Batch(rescan, m.startNextQueued(), clear)

	case removeNotifClearMsg:
		m.removeNotifMsg = ""
		return m, nil

	case searchResultMsg:
		m.handleSearchResult(msg)
		return m, nil

	case batchProgressMsg:
		return m.handleBatchProgress(msg)

	case managerRescanMsg:
		if msg.err != nil {
			m.statusMsg = "refresh error: " + msg.err.Error()
			return m, nil
		}
		// Index previous entries so we can preserve cached metadata.
		prev := make(map[string]model.Package)
		var next []model.Package
		for _, p := range m.allPkgs {
			if p.Source == msg.source {
				prev[p.Key()] = p
			} else {
				next = append(next, p)
			}
		}
		for _, p := range msg.pkgs {
			if old, ok := prev[p.Key()]; ok {
				if p.Description == "" {
					p.Description = old.Description
				}
				if len(p.DependsOn) == 0 {
					p.DependsOn = old.DependsOn
				}
				if len(p.RequiredBy) == 0 {
					p.RequiredBy = old.RequiredBy
				}
				if p.SizeBytes == 0 {
					p.SizeBytes = old.SizeBytes
				}
			}
			if p.Description == "" {
				if desc, ok := m.descCache.Get(p.Key()); ok && desc != "" {
					p.Description = desc
				}
			}
			if note, ok := m.userNotes[p.Key()]; ok {
				p.Description = note
			}
			if latest, ok := msg.updates[p.Key()]; ok {
				p.LatestVersion = latest
			}
			next = append(next, p)
		}
		sort.Slice(next, func(i, j int) bool {
			return next[i].Name < next[j].Name
		})
		m.allPkgs = next
		manager.SaveScanCache(m.allPkgs)
		for _, p := range next {
			if p.Key() == m.detailPkg.Key() { // the open page shows it too
				m.detailPkg.Version, m.detailPkg.LatestVersion = p.Version, p.LatestVersion
			}
		}
		m.tabs = buildTabs(m.allPkgs)
		m.applyFilter()
		return m, nil

	case scanStartMsg:
		cmds := scanManagerCmds()
		if len(cmds) == 0 {
			// No available managers — don't leave the UI pinned in the
			// "scanning" state forever. Emit an empty scanDoneMsg directly.
			return m, func() tea.Msg { return scanDoneMsg{} }
		}
		m.scanning = true
		m.scanTotal = msg.total
		m.scanCompleted = 0
		m.scanAccum = m.scanAccum[:0]
		m.scanFailed = m.scanFailed[:0]
		m.scanCurrentMgr = ""
		m.progress = newScanProgress()
		return m, tea.Batch(cmds...)

	case scanManagerDoneMsg:
		if msg.err != nil {
			m.scanFailed = append(m.scanFailed, string(msg.source))
		} else {
			m.scanAccum = append(m.scanAccum, msg.pkgs...)
		}
		m.scanCompleted++
		m.scanCurrentMgr = string(msg.source)
		if m.scanCompleted >= m.scanTotal {
			pkgs := m.scanAccum
			failed := append([]string(nil), m.scanFailed...)
			m.scanAccum = nil
			return m, func() tea.Msg {
				sort.Slice(pkgs, func(i, j int) bool { return pkgs[i].Name < pkgs[j].Name })
				// Save whatever succeeded. Consistently-broken managers
				// (e.g. bun with no globals always exits 1) must not be
				// able to veto caching the other 9 managers' data —
				// otherwise the cache goes stale forever and the user
				// sees a permanent "loaded from cache (Nh old)" message.
				manager.SaveScanCache(pkgs)
				return scanDoneMsg{pkgs: pkgs, failedManagers: failed}
			}
		}
		return m, m.progress.SetPercent(float64(m.scanCompleted) / float64(m.scanTotal))

	case titleTickMsg:
		const titleText = "GlazePKG"
		if m.titleReveal < len(titleText) {
			m.titleReveal++
			return m, titleTick()
		}
		return m, nil

	case progress.FrameMsg:
		pm, cmd := m.progress.Update(msg)
		m.progress = pm.(progress.Model)
		return m, cmd

	case scanDoneMsg:
		m.scanning = false
		m.scanTotal = 0
		m.scanCompleted = 0
		m.scanCurrentMgr = ""
		if msg.err != nil {
			m.statusMsg = "scan error: " + msg.err.Error()
			return m, nil
		}
		m.allPkgs = msg.pkgs
		// Apply user notes immediately so they're visible before descriptions load
		for i := range m.allPkgs {
			if note, ok := m.userNotes[m.allPkgs[i].Key()]; ok {
				m.allPkgs[i].Description = note
			}
		}
		m.tabs = buildTabs(m.allPkgs)
		m.applyFilter()
		switch {
		case msg.fromCache:
			age := manager.ScanCacheAge()
			m.statusMsg = fmt.Sprintf("loaded from cache (%s old) — press r to rescan", formatDuration(age))
		case len(msg.failedManagers) > 0:
			m.statusMsg = fmt.Sprintf("rescan complete — %d packages (%s scan failed)",
				len(msg.pkgs), strings.Join(msg.failedManagers, ", "))
		default:
			m.statusMsg = fmt.Sprintf("rescan complete — %d packages", len(msg.pkgs))
		}
		// Dispatch background description fetch (skip packages with user notes)
		m.loadingDescs = true
		return m, fetchDescriptions(m.allPkgs, m.descCache, m.userNotes)

	case descriptionsDoneMsg:
		m.loadingDescs = false
		// Merge fetched descriptions (user-noted packages were excluded from fetch)
		for i := range m.allPkgs {
			key := m.allPkgs[i].Key()
			if _, hasNote := m.userNotes[key]; hasNote {
				continue
			}
			if desc, ok := msg.descs[key]; ok {
				m.allPkgs[i].Description = desc
			}
		}
		m.applyFilter()
		// Dispatch background update check and dependency fetch in parallel
		m.loadingUpdates = true
		m.loadingDeps = true
		return m, tea.Batch(
			fetchUpdates(m.allPkgs, m.updateCache),
			fetchDependencies(m.allPkgs, m.depsCache),
		)

	case updatesDoneMsg:
		m.loadingUpdates = false
		for i := range m.allPkgs {
			if latest, ok := msg.updates[m.allPkgs[i].Key()]; ok {
				m.allPkgs[i].LatestVersion = latest
			}
		}
		m.applyFilter()
		return m, nil

	case depsDoneMsg:
		m.loadingDeps = false
		for i := range m.allPkgs {
			key := m.allPkgs[i].Key()
			if deps, ok := msg.deps[key]; ok && len(deps) > 0 {
				m.allPkgs[i].DependsOn = deps
			}
		}
		m.applyFilter()
		return m, nil

	case pkgHelpMsg:
		m.pkgHelpLines = msg.lines
		m.pkgHelpIsMan = false
		m.pkgHelpScroll = 0
		m.statusMsg = "" // clear "loading help..." set at trigger
		return m, m.openModal(ModalPkgHelp)

	case manPageMsg:
		m.pkgHelpLines = msg.lines
		m.pkgHelpScroll = 0
		m.pkgHelpIsMan = true
		m.statusMsg = ""
		return m, m.openModal(ModalPkgHelp)

	case snapshotSavedMsg:
		if msg.err != nil {
			m.statusMsg = "snapshot error: " + msg.err.Error()
		} else {
			m.statusMsg = "snapshot saved: " + msg.path
		}
		return m, nil

	case diffComputedMsg:
		if msg.err != nil {
			m.statusMsg = msg.err.Error()
			return m, nil
		}
		m.currentDiff = msg.diff
		m.diffSince = msg.since
		m.diffScroll = 0
		m.statusMsg = ""
		m.view = viewDiff
		return m, nil

	case detailLoadedMsg:
		if msg.err != nil {
			m.statusMsg = "detail error: " + msg.err.Error()
			return m, nil
		}
		// Carry over LatestVersion and Source from the list entry,
		// since QueryDetail always returns Source=pacman even for AUR.
		if m.cursor < len(m.filteredPkgs) {
			listPkg := m.filteredPkgs[m.cursor]
			if listPkg.Name == msg.pkg.Name {
				msg.pkg.LatestVersion = listPkg.LatestVersion
				msg.pkg.Source = listPkg.Source
			}
		}
		m.detailPkg = msg.pkg
		m.view = viewDetail
		return m, nil

	case updateAvailableMsg:
		m.updateBanner = fmt.Sprintf("↑ %s → %s available — %s", m.version, msg.latest, updater.Managed().UpgradeHint())
		return m, nil

	case exportDoneMsg:
		if msg.err != nil {
			m.statusMsg = "export error: " + msg.err.Error()
		} else {
			m.statusMsg = "exported: " + msg.path
		}
		return m, nil
	case openURLMsg:
		if msg.err != nil {
			m.statusMsg = "could not open browser: " + msg.err.Error()
		}
		return m, nil
	}

	if m.view == viewSearch && m.searchInput.Focused() {
		var cmd tea.Cmd
		m.searchInput, cmd = m.searchInput.Update(msg)
		return m, cmd
	}

	if m.filtering {
		var cmd tea.Cmd
		m.filterInput, cmd = m.filterInput.Update(msg)
		m.applyFilter()
		return m, cmd
	}

	if m.editingDesc {
		var cmd tea.Cmd
		m.descInput, cmd = m.descInput.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := normalizeHotkey(msg.String())

	// Quit — cancel any in-flight upgrade first
	if key == "ctrl+c" {
		if m.upgradeCancel != nil {
			m.upgradeCancel()
			m.upgradeCancel = nil
		}
		if m.removeCancel != nil {
			m.removeCancel()
			m.removeCancel = nil
		}
		return m, tea.Quit
	}

	// Modal guard: a modal absorbs all input while open.
	if m.modal != ModalNone {
		return m.handleModalKey(msg)
	}

	// Clear status message on any non-modal keypress.
	m.statusMsg = ""

	// Edit mode intercepts keys
	if m.editingDesc {
		switch key {
		case "esc":
			m.editingDesc = false
			m.descInput.Blur()
			return m, nil
		case "enter":
			m.editingDesc = false
			m.descInput.Blur()
			desc := strings.TrimSpace(m.descInput.Value())
			pkgKey := m.detailPkg.Key()
			if desc == "" {
				delete(m.userNotes, pkgKey)
			} else {
				m.userNotes[pkgKey] = desc
			}
			m.detailPkg.Description = desc
			// Update in allPkgs too
			for i := range m.allPkgs {
				if m.allPkgs[i].Key() == pkgKey {
					m.allPkgs[i].Description = desc
					break
				}
			}
			m.applyFilter()
			if err := snapshot.SaveNotes(m.userNotes); err != nil {
				m.statusMsg = "note save error: " + err.Error()
			} else {
				m.statusMsg = "description saved"
			}
			return m, nil
		default:
			var cmd tea.Cmd
			m.descInput, cmd = m.descInput.Update(msg)
			return m, cmd
		}
	}

	// Filter mode intercepts keys
	if m.filtering {
		switch key {
		case "esc":
			m.filtering = false
			m.filterInput.Blur()
			m.filterInput.SetValue("")
			m.applyFilter()
			return m, nil
		case "enter":
			m.filtering = false
			m.filterInput.Blur()
			return m, nil
		case "up", "down", "pgup", "pgdown":
			return m.handleListKey(key)
		default:
			var cmd tea.Cmd
			prev := m.filterInput.Value()
			m.filterInput, cmd = m.filterInput.Update(msg)
			if m.filterInput.Value() != prev {
				m.scroll = 0
				m.cursor = 0
			}
			m.applyFilter()
			return m, cmd
		}
	}

	switch m.view {
	case viewList:
		return m.handleListKey(key)
	case viewDetail:
		return m.handleDetailKey(key)
	case viewDiff:
		return m.handleDiffKey(key)
	case viewSearch:
		return m.handleSearchKey(msg)
	}

	return m, nil
}

func (m *Model) handleListKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "q":
		if m.upgradeInFlight || m.removeInFlight {
			m.statusMsg = "operation in progress — press ctrl+c to force quit"
			return m, nil
		}
		return m, tea.Quit
	case "esc":
		if m.multiSelect {
			m.toggleMultiSelect()
		} else if m.sizeFilter > 0 {
			m.sizeFilter = 0
			m.applyFilter()
		} else if m.filterInput.Value() != "" {
			m.filterInput.SetValue("")
			m.applyFilter()
		}
	case "/", "ctrl+f":
		m.filtering = true
		m.filterInput.Focus()
		return m, textinput.Blink
	case "?", "h":
		return m, m.openModal(ModalHelp)
	case "tab":
		if len(m.tabs) > 0 {
			m.selectTab((m.activeTab + 1) % len(m.tabs))
		}
	case "shift+tab":
		if len(m.tabs) > 0 {
			m.selectTab((m.activeTab + len(m.tabs) - 1) % len(m.tabs))
		}
	case "j", "down":
		if m.cursor < len(m.filteredPkgs)-1 {
			m.cursor++
		}
		m.scroll = m.calculateScroll()
	case "k", "up":
		if m.cursor > 0 {
			m.cursor--
		}
		m.scroll = m.calculateScroll()
	case "g", "home":
		m.cursor = 0
		m.scroll = 0
	case "G", "end":
		if len(m.filteredPkgs) > 0 {
			m.cursor = len(m.filteredPkgs) - 1
			m.scroll = len(m.filteredPkgs) - m.tableHeight
			if m.scroll < 0 {
				m.scroll = 0
			}
		}
	case "ctrl+d":
		m.cursor += max(m.tableHeight/2, 1)
		if m.cursor >= len(m.filteredPkgs) {
			m.cursor = max(0, len(m.filteredPkgs)-1)
		}
		m.scroll = m.calculateScroll()
	case "ctrl+u":
		m.cursor -= max(m.tableHeight/2, 1)
		if m.cursor < 0 {
			m.cursor = 0
		}
		m.scroll = m.calculateScroll()
	case "pgdown":
		m.cursor += max(m.tableHeight, 1)
		if m.cursor >= len(m.filteredPkgs) {
			m.cursor = max(0, len(m.filteredPkgs)-1)
		}
		m.scroll = m.calculateScroll()
	case "pgup":
		m.cursor -= max(m.tableHeight, 1)
		if m.cursor < 0 {
			m.cursor = 0
		}
		m.scroll = m.calculateScroll()
	case "enter":
		if len(m.filteredPkgs) > 0 && m.cursor < len(m.filteredPkgs) {
			pkg := m.filteredPkgs[m.cursor]
			if pkg.Source == model.SourcePacman || pkg.Source == model.SourceAUR {
				return m, loadDetail(pkg.Name)
			}
			// For non-pacman, show what we have
			m.detailPkg = pkg
			m.view = viewDetail
		}
	case "f":
		m.sizeFilter = (m.sizeFilter + 1) % len(sizeFilters)
		m.applyFilter()
		if m.sizeUnknown > 0 {
			m.statusMsg = fmt.Sprintf("%d more have no known size", m.sizeUnknown)
		}
	case "r":
		m.scanning = true
		m.statusMsg = "rescanning..."
		return m, tea.Batch(m.spinner.Tick, forceRescan)
	case "s":
		m.statusMsg = "saving snapshot..."
		return m, saveSnapshot(m.allPkgs)
	case "d":
		m.statusMsg = "computing diff..."
		return m, computeDiff(m.allPkgs)
	case "e":
		m.exportCursor = 0
		return m, m.openModal(ModalExport)
	case "i":
		return m, m.enterSearchView()
	case "m":
		m.toggleMultiSelect()
	case "t":
		return m, m.openThemePicker()
	case " ":
		if m.multiSelect {
			m.toggleSelection()
		}
	case "u", "x":
		if m.multiSelect {
			if key == "u" {
				return m, m.batchUpgradeSelected()
			}
			return m, m.batchRemoveSelected()
		}
		pkg, ok := m.selectedPackage()
		if !ok {
			return m, nil
		}
		m.detailPkg = pkg
		if key == "u" {
			return m, m.upgradeDetailPackage()
		}
		return m, m.removeDetailPackage()
	case "U":
		return m, m.systemUpdate()
	case "Q":
		return m, m.openQueue()
	}
	return m, nil
}

func (m *Model) selectTab(i int) {
	m.activeTab = i
	m.cursor = 0
	m.scroll = 0
	m.applyFilter()
}

func (m Model) selectedPackage() (model.Package, bool) {
	if m.cursor < 0 || len(m.filteredPkgs) == 0 || m.cursor >= len(m.filteredPkgs) {
		return model.Package{}, false
	}
	return m.filteredPkgs[m.cursor], true
}

// selectedDepName returns the dependency name under the deps modal cursor.
// DependsOn entries come first, then RequiredBy, matching depsBody's order.
func (m *Model) selectedDepName() string {
	deps := m.detailPkg.DependsOn
	idx := m.depsCursor
	if idx >= 0 && idx < len(deps) {
		return deps[idx]
	}
	idx -= len(deps)
	if idx >= 0 && idx < len(m.detailPkg.RequiredBy) {
		return m.detailPkg.RequiredBy[idx]
	}
	return ""
}

// findPackageByName returns the first scanned package with the given name.
func (m *Model) findPackageByName(name string) (model.Package, bool) {
	for _, p := range m.allPkgs {
		if p.Name == name {
			return p, true
		}
	}
	return model.Package{}, false
}

func (m *Model) handleDetailKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q":
		m.view = viewList
	case "e":
		m.editingDesc = true
		m.descInput.SetValue(m.detailPkg.Description)
		m.descInput.Focus()
		return m, textinput.Blink
	case "d":
		if len(m.detailPkg.DependsOn) > 0 || len(m.detailPkg.RequiredBy) > 0 {
			m.depsCursor = 0
			return m, m.openModal(ModalDeps)
		}
	case "?":
		return m, m.openModal(ModalHelp)
	case "h":
		m.statusMsg = "loading help..."
		return m, fetchPkgHelp(m.detailPkg.Name)
	case "u":
		return m, m.upgradeDetailPackage()
	case "x":
		return m, m.removeDetailPackage()
	case "o":
		if u := packageURL(m.detailPkg); u != "" {
			return m, openURLCmd(u)
		}
		m.statusMsg = "no URL available for this package"
	case "m":
		if !manAvailable() {
			m.statusMsg = "man is not available"
			return m, nil
		}
		m.statusMsg = "loading man page..."
		return m, fetchManPage(m.detailPkg.Name)
	case "Q":
		return m, m.openQueue()
	}
	return m, nil
}

func (m *Model) handleDiffKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q", "d":
		m.view = viewList
	case "j", "down":
		m.scrollDiff(1)
	case "k", "up":
		m.scrollDiff(-1)
	case "pgdown", "ctrl+d":
		m.scrollDiff(m.height / 2)
	case "pgup", "ctrl+u":
		m.scrollDiff(-m.height / 2)
	case "g", "home":
		m.diffScroll = 0
	case "G", "end":
		m.scrollDiff(len(m.diffLines()))
	}
	return m, nil
}

// openThemePicker initializes theme list and prevThemeID, then opens ModalTheme.
// Returns the animation-tick Cmd from openModal.
func (m *Model) openThemePicker() tea.Cmd {
	// Build theme list: System first, then all named themes
	systemTheme := config.Theme{
		ID:      "system",
		Name:    "System (uses terminal colors)",
		Palette: config.SystemPalette(),
	}
	all := config.AllThemes()
	m.themeList = append([]config.Theme{systemTheme}, all...)
	m.prevThemeID = m.appConfig.Appearance.Theme
	m.themeCursor = 0
	for i, t := range m.themeList {
		if t.ID == m.prevThemeID {
			m.themeCursor = i
			break
		}
	}
	return m.openModal(ModalTheme)
}

// refreshInputStyles updates text input and spinner styles after a theme change.
func (m *Model) refreshInputStyles() {
	m.filterInput.PromptStyle = StyleFilterPrompt
	m.filterInput.TextStyle = StyleFilterText
	m.descInput.PromptStyle = StyleDetailKey
	m.descInput.TextStyle = StyleDetailVal
	m.passwordInput.PromptStyle = StyleDim
	m.passwordInput.TextStyle = StyleNormal
	m.searchInput.PromptStyle = lipgloss.NewStyle().Foreground(ColorCyan)
	m.searchInput.TextStyle = StyleNormal
	m.spinner.Style = lipgloss.NewStyle().Foreground(ColorBlue)
}

func (m *Model) applyFilter() {
	source := ""
	if m.activeTab < len(m.tabs) {
		source = m.tabs[m.activeTab].Source
	}
	query := m.filterInput.Value()

	// First filter by source tab
	var tabFiltered []model.Package
	for _, p := range m.allPkgs {
		if source != "" && string(p.Source) != source {
			continue
		}
		// ALL tab hides select sources; they only show in their own tab.
		if source == "" && hiddenFromAllSources[p.Source] {
			continue
		}
		tabFiltered = append(tabFiltered, p)
	}

	m.sizeUnknown = 0
	if m.sizeFilter > 0 {
		sf := sizeFilters[m.sizeFilter]
		var matched []model.Package
		for _, p := range tabFiltered {
			if sf.MinBytes == -1 {
				// Special "Has updates" filter
				if p.LatestVersion != "" && p.LatestVersion != p.Version {
					matched = append(matched, p)
				}
				continue
			}
			if p.SizeBytes == 0 {
				m.sizeUnknown++
				continue
			}
			if sf.MinBytes > 0 && p.SizeBytes < sf.MinBytes {
				continue
			}
			if sf.MaxBytes > 0 && p.SizeBytes >= sf.MaxBytes {
				continue
			}
			matched = append(matched, p)
		}
		sort.Slice(matched, func(i, j int) bool {
			return matched[i].SizeBytes > matched[j].SizeBytes
		})
		tabFiltered = matched
	}

	// Then apply ranked search (name prefix > name contains > description, with fuzzy fallback)
	m.filteredPkgs = rankPackages(tabFiltered, query)

	// Keep cursor and scroll in range after the result set changes size. Floor
	// the viewport height so state can't escape range before the first resize.
	visible := max(m.tableHeight, 1)
	maxScroll := max(0, len(m.filteredPkgs)-visible)
	if m.cursor >= len(m.filteredPkgs) {
		m.cursor = max(0, len(m.filteredPkgs)-1)
	}
	m.scroll = max(0, min(m.scroll, maxScroll))
	if m.cursor < m.scroll {
		m.cursor = m.scroll
	}
	if m.cursor >= m.scroll+visible {
		m.scroll = min(m.cursor-visible+1, maxScroll)
	}
}

func (m Model) View() string {
	if m.width == 0 {
		return ""
	}

	base := m
	below := m.renderProgress()
	if below != "" {
		base.height -= lipgloss.Height(below)
	}

	var b strings.Builder
	switch m.view { // detail and search carry their own title and key bar
	case viewList:
		b.WriteString(m.renderHeader())
		b.WriteString("\n")
		m.renderListView(&b)
	case viewDetail:
		b.WriteString(renderDetail(&base))
	case viewDiff:
		b.WriteString(m.renderHeader())
		b.WriteString("\n\n")
		b.WriteString(base.renderDiff())
	case viewSearch:
		b.WriteString(base.renderSearchView())
	}
	if below != "" {
		b.WriteString("\n" + below)
	}
	if m.view == viewList || m.view == viewDiff {
		b.WriteString("\n" + m.renderFooter())
	}
	return m.renderModal(b.String())
}

// renderProgress shows what is running or just finished, or "".
func (m Model) renderProgress() string {
	var lines []string
	if len(m.batchLog) > 0 {
		maxShow := 4
		if !m.upgradeInFlight {
			maxShow = 8 // show more after completion
		}
		for _, entry := range m.batchLog[max(len(m.batchLog)-maxShow, 0):] {
			icon := lipgloss.NewStyle().Foreground(ColorGreen).Render("  ✓ ")
			line := StyleDim.Render(entry.name)
			if entry.status == "failed" {
				icon = lipgloss.NewStyle().Foreground(ColorRed).Render("  ✗ ")
				if entry.err != "" {
					line += StyleDim.Render(" — " + truncateToWidth(entry.err, 60))
				}
			}
			lines = append(lines, icon+line)
		}
	}
	if m.upgradeNotifMsg != "" {
		opLabel := "UPGRADE"
		if m.batchOpLabel != "" {
			opLabel = strings.ToUpper(m.batchOpLabel)
		}
		lines = append(lines, "  "+renderOpNotification(m.upgradeNotifMsg, m.upgradeNotifErr, m.upgradeInFlight, opLabel, m.spinner.View()))
	}
	if m.removeNotifMsg != "" {
		lines = append(lines, "  "+renderOpNotification(m.removeNotifMsg, m.removeNotifErr, m.removeInFlight, "REMOVE", m.spinner.View()))
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderListView(b *strings.Builder) {
	// Outer panel sizing matches the detail view: leave 3 cols of horizontal
	// margin on each side, clamped between 40 and 120 so the panel stays
	// readable on narrow terminals but doesn't stretch absurdly wide on
	// ultrawide ones. Inner width subtracts the panel's border(2)+padding(4).
	outerMaxW := m.width - 6
	if outerMaxW < 40 {
		outerMaxW = 40
	}
	if outerMaxW > 120 {
		outerMaxW = 120
	}
	innerW := outerMaxW - 6

	// Tabs — centered within the panel's inner width.
	var panelContent strings.Builder
	if len(m.tabs) > 0 {
		tabs := renderTabs(m.tabs, m.activeTab, innerW)
		panelContent.WriteString(lipgloss.PlaceHorizontal(innerW, lipgloss.Center, tabs))
		panelContent.WriteString("\n")
		panelContent.WriteString(StyleDim.Render(strings.Repeat("─", innerW)))
		panelContent.WriteString("\n")
	}

	// Filter line (search input or active-filter display).
	if m.filtering {
		panelContent.WriteString("\n")
		panelContent.WriteString(m.filterInput.View())
		panelContent.WriteString("\n")
	} else if m.filterInput.Value() != "" {
		panelContent.WriteString("\n")
		panelContent.WriteString(StyleFilterPrompt.Render("/ "))
		panelContent.WriteString(StyleFilterText.Render(m.filterInput.Value()))
		panelContent.WriteString("\n")
	}

	// Scanning indicator. Live scans show a progress bar driven by
	// per-manager completions; cache loads (no scanTotal) fall back to a
	// spinner since there's nothing meaningful to measure.
	if m.scanning {
		panelContent.WriteString("\n")
		if m.scanTotal > 0 {
			barW := innerW - 4
			if barW > 60 {
				barW = 60
			}
			if barW < 20 {
				barW = 20
			}
			pr := m.progress
			pr.Width = barW
			label := fmt.Sprintf("Scanning %d/%d managers", m.scanCompleted, m.scanTotal)
			if m.scanCurrentMgr != "" && m.scanCompleted < m.scanTotal {
				label += " — last: " + m.scanCurrentMgr
			}
			panelContent.WriteString(lipgloss.PlaceHorizontal(innerW, lipgloss.Center, label))
			panelContent.WriteString("\n")
			panelContent.WriteString(lipgloss.PlaceHorizontal(innerW, lipgloss.Center, pr.View()))
			panelContent.WriteString("\n")
		} else {
			spinLine := m.spinner.View() + " Scanning package managers..."
			panelContent.WriteString(lipgloss.PlaceHorizontal(innerW, lipgloss.Center, spinLine))
			panelContent.WriteString("\n")
		}
		b.WriteString(renderOuterPanel(panelContent.String(), outerMaxW, m.width))
		return
	}

	showSize := m.sizeFilter > 0 && sizeFilters[m.sizeFilter].MinBytes != -1
	if len(m.filteredPkgs) == 0 {
		panelContent.WriteString("\n" + StyleDim.Width(innerW).Align(lipgloss.Center).Render(m.emptyListText()) + "\n")
	} else {
		panelContent.WriteString(m.renderPackageTable(innerW, showSize))
	}

	// Loading indicators, inside the panel so they don't break the frame.
	if m.loadingDescs {
		panelContent.WriteString("\n")
		line := m.spinner.View() + StyleDim.Render(" Loading descriptions...")
		panelContent.WriteString(lipgloss.PlaceHorizontal(innerW, lipgloss.Center, line))
	} else if m.loadingUpdates || m.loadingDeps {
		panelContent.WriteString("\n")
		line := m.spinner.View() + StyleDim.Render(" Loading details...")
		panelContent.WriteString(lipgloss.PlaceHorizontal(innerW, lipgloss.Center, line))
	}

	b.WriteString(renderOuterPanel(panelContent.String(), outerMaxW, m.width))
}

// emptyListText says why the list is empty and which key helps.
func (m Model) emptyListText() string {
	query := strings.TrimSpace(m.filterInput.Value())
	tab := ""
	if m.activeTab > 0 && m.activeTab < len(m.tabs) {
		tab = m.tabs[m.activeTab].Label
	}
	switch {
	case query != "" && tab != "":
		return fmt.Sprintf("Nothing in %s matches “%s”. tab goes to the next manager, i looks for new packages.", tab, query)
	case query != "":
		return fmt.Sprintf("Nothing installed matches “%s”. i looks for new packages.", query)
	case m.sizeFilter > 0:
		return "Nothing here. f goes to the next filter, esc shows everything."
	}
	return "No packages found. r scans again, i looks for something to install."
}

// renderOuterPanel wraps content in a rounded-border outer panel and
// centers it horizontally within the terminal width.
func renderOuterPanel(content string, outerMaxW, termW int) string {
	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorSubtext).
		Padding(0, 2).
		Width(outerMaxW).
		Render(content)

	pw := lipgloss.Width(panel)
	pad := (termW - pw) / 2
	if pad < 0 {
		pad = 0
	}
	leftPad := strings.Repeat(" ", pad)
	lines := strings.Split(panel, "\n")
	var out strings.Builder
	for i, line := range lines {
		out.WriteString(leftPad)
		out.WriteString(line)
		if i < len(lines)-1 {
			out.WriteString("\n")
		}
	}
	return out.String()
}

func formatDuration(d time.Duration) string {
	if d < 0 {
		return "unknown"
	}
	if d < time.Minute {
		return "just now"
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	days := int(d.Hours() / 24)
	if days == 1 {
		return "1 day"
	}
	return fmt.Sprintf("%d days", days)
}

func (m *Model) runUpgradeRequest(req upgradeRequest) tea.Cmd {
	ctx, cancel := context.WithCancel(context.Background())
	m.upgradeCancel = cancel
	if asksOnTerminal(req.pkg.Source, req.cmd) {
		return m.runOnTerminal(ctx, req.cmd, func(err error) tea.Msg {
			cancel()
			return upgradeResultMsg{pkg: req.pkg, err: err, opLabel: req.opLabel}
		})
	}
	// Rebuild the command with context so it can be cancelled on quit
	ctxCmd := exec.CommandContext(ctx, req.cmd.Args[0], req.cmd.Args[1:]...)
	ctxCmd.Dir = req.cmd.Dir
	ctxCmd.Env = req.cmd.Env
	return func() tea.Msg {
		defer cancel()
		if req.password != "" {
			ctxCmd.Stdin = strings.NewReader(req.password + "\n")
			req.password = ""
		}
		out, err := ctxCmd.CombinedOutput()
		if err != nil {
			msg := extractErrorLines(string(out))
			if msg != "" {
				err = fmt.Errorf("%w: %s", err, msg)
			}
		}
		return upgradeResultMsg{pkg: req.pkg, err: err, opLabel: req.opLabel}
	}
}

// extractErrorLines pulls the meaningful error from command output.
// Looks for lines starting with "E:", "error:", "Error:", "fatal:", or
// "Sorry," (sudo). Falls back to the last non-empty line if nothing
// matches. Strips sudo password prompts.
func extractErrorLines(raw string) string {
	lines := strings.Split(raw, "\n")
	var errLines []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Skip sudo password prompts
		if strings.Contains(line, "password") && strings.Contains(line, ":") && len(line) < 80 {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "e:") ||
			strings.HasPrefix(lower, "error:") ||
			strings.HasPrefix(lower, "error -") ||
			strings.HasPrefix(lower, "fatal:") ||
			strings.HasPrefix(lower, "sorry,") {
			errLines = append(errLines, line)
		}
	}
	if len(errLines) > 0 {
		return truncateToWidth(strings.Join(errLines, "; "), 200)
	}
	// Fallback: last non-empty line
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line != "" && !strings.Contains(line, "password") {
			return truncateToWidth(line, 200)
		}
	}
	return ""
}

func (m *Model) executePendingUpgrade() tea.Cmd {
	if m.pendingUpgrade == nil {
		return nil
	}
	req := *m.pendingUpgrade
	if usesSudo(req.cmd) {
		req.password = m.passwordInput.Value()
	}
	m.pendingUpgrade = nil
	m.passwordInput.SetValue("")
	m.passwordInput.Blur()
	if m.upgradeInFlight || m.removeInFlight {
		m.opQueue = append(m.opQueue, queuedOp{upgrade: req})
		m.statusMsg = fmt.Sprintf("queued %s of %s (Q to view)", req.opLabel, req.pkg.Name)
		return nil
	}
	return m.startUpgrade(req)
}

// recordHistory logs what the TUI did, so `gpk history` shows it and
// `gpk undo` takes back this and not an older command.
func recordHistory(group int64, op string, pkgs ...model.Package) {
	hop := snapshot.OpUpgrade
	switch op {
	case "install":
		hop = snapshot.OpInstall
	case "remove":
		hop = snapshot.OpRemove
	}
	items := make([]snapshot.HistoryItem, len(pkgs))
	for i, p := range pkgs {
		items[i] = snapshot.HistoryItem{Group: group, Time: time.Now(), Op: hop, Source: p.Source, Name: p.Name}
		if hop == snapshot.OpUpgrade {
			items[i].PrevVersion, items[i].Version = p.Version, p.LatestVersion
		} else {
			items[i].Version = p.Version
		}
	}
	_ = snapshot.AppendHistory(items...)
}

// startUpgrade marks an upgrade in flight and runs it.
func (m *Model) startUpgrade(req upgradeRequest) tea.Cmd {
	m.upgradeInFlight = true
	m.upgradingPkgName = req.pkg.Name
	m.upgradeNotifMsg = fmt.Sprintf("%s %s...", gerund(req.opLabel), req.pkg.Name)
	m.upgradeNotifErr = false
	return tea.Batch(m.spinner.Tick, m.runUpgradeRequest(req))
}

// startNextQueued pops and starts the next queued operation, returning its
// command, or nil when the queue is empty.
func (m *Model) startNextQueued() tea.Cmd {
	if len(m.opQueue) == 0 {
		return nil
	}
	op := m.opQueue[0]
	m.opQueue = m.opQueue[1:]
	if op.isRemove {
		return m.startRemove(op.remove)
	}
	return m.startUpgrade(op.upgrade)
}

// openQueue shows the operation queue modal, or a hint when it is empty.
func (m *Model) openQueue() tea.Cmd {
	if len(m.opQueue) == 0 {
		m.statusMsg = "operation queue is empty"
		return nil
	}
	m.queueCursor = 0
	return m.openModal(ModalQueue)
}

// cancelQueuedOp drops the queued operation at index i.
func (m *Model) cancelQueuedOp(i int) {
	if i < 0 || i >= len(m.opQueue) {
		return
	}
	m.opQueue = append(m.opQueue[:i], m.opQueue[i+1:]...)
	if m.queueCursor >= len(m.opQueue) && m.queueCursor > 0 {
		m.queueCursor--
	}
}

// The stops of a confirm window, in tab order.
const (
	focusPassword = iota
	focusYes
	focusNo
)

const (
	removeOnly     = "Remove package only"
	removeWithDeps = "Remove package + orphaned deps"
)

// sudoAsks reports whether sudo would ask for a password now. It doesn't when
// it was used a moment ago or needs none.
var sudoAsks = func() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "sudo", "-n", "true").Run() != nil
}

func usesSudo(cmd *exec.Cmd) bool {
	return cmd != nil && len(cmd.Args) > 0 && cmd.Args[0] == "sudo"
}

// openConfirm opens a confirm window with the password field focused when
// there is one to fill in. Without one, a removal starts on No, so x and a
// stray enter remove nothing.
func (m *Model) openConfirm(t ModalType, sudo bool) tea.Cmd {
	m.askPassword = sudo && sudoAsks()
	m.passwordInput.SetValue("")
	if m.askPassword {
		m.confirmFocus = focusPassword
		m.passwordInput.Focus()
		return tea.Batch(m.openModal(t), textinput.Blink)
	}
	m.confirmFocus = focusYes
	if t == ModalConfirmRemove || t == ModalConfirmBatch && m.pendingBatch.op == "remove" {
		m.confirmFocus = focusNo
	}
	m.passwordInput.Blur()
	return m.openModal(t)
}

func (m *Model) cancelUpgradeConfirm() {
	if m.pendingUpgrade != nil {
		m.statusMsg = m.pendingUpgrade.opLabel + " cancelled"
	}
	m.pendingUpgrade = nil
	m.passwordInput.SetValue("")
	m.passwordInput.Blur()
}

// passwordField is the sudo password line of a confirm window, or "".
func (m *Model) passwordField() string {
	if !m.askPassword {
		return ""
	}
	return "\n" + lipgloss.NewStyle().Foreground(ColorYellow).Render("your password, for sudo:") +
		"\n" + m.passwordInput.View() + "\n"
}

// confirmButtons draws Yes and No with the focused one filled in.
func (m *Model) confirmButtons() string {
	style := func(focus int, c lipgloss.TerminalColor) lipgloss.Style {
		if m.confirmFocus == focus {
			return lipgloss.NewStyle().Bold(true).Background(c).Foreground(ColorBase)
		}
		return lipgloss.NewStyle().Bold(true).Foreground(ColorSubtext)
	}
	return "    " + style(focusYes, ColorGreen).Render("  Yes  ") + "   " + style(focusNo, ColorRed).Render("  No  ")
}

// upgradeConfirmBody renders the confirm-upgrade modal body: action summary,
// optional password field, Yes/No buttons with focus highlight on m.confirmFocus.
func upgradeConfirmBody(m *Model) string {
	req := m.pendingUpgrade
	if req == nil {
		return ""
	}
	var b strings.Builder
	title := "Upgrade"
	if req.opLabel == "install" {
		title = "Install"
	}
	b.WriteString(StyleNormal.Render(fmt.Sprintf("%s %s (%s)?", title, req.pkg.Name, sourceLabel(req.pkg.Source))))
	b.WriteString("\n\n")
	b.WriteString(StyleDim.Render("command:"))
	b.WriteString("\n")
	cmdStyle := lipgloss.NewStyle().Foreground(ColorCyan)
	b.WriteString(cmdStyle.Render(req.cmdStr))
	b.WriteString("\n")

	b.WriteString(m.passwordField())
	if req.privileged && !usesSudo(req.cmd) {
		hint := "requires an elevated terminal"
		if asksOnTerminal(req.pkg.Source, req.cmd) {
			hint = "runs in this terminal and may ask for your password"
		}
		b.WriteString("\n" + lipgloss.NewStyle().Foreground(ColorYellow).Render(hint))
		b.WriteString("\n")
	}
	b.WriteString("\n" + m.confirmButtons())
	return b.String()
}

// upgradeCmdFor returns the non-interactive upgrade command when the manager
// supports it (pacman, aur, apt, dnf, chocolatey), falling back to the
// interactive command. The TUI's modal already serves as user confirmation,
// so a second pacman/yay prompt is both redundant and broken — once the
// upgrade subprocess opens, the TUI is no longer connected to a tty that can
// answer y/N.
func upgradeCmdFor(mgr manager.Manager, up manager.Upgrader, name string) *exec.Cmd {
	if ni, ok := mgr.(manager.NonInteractiveUpgrader); ok {
		if cmd := ni.UpgradeCmdYes(name); cmd != nil {
			return cmd
		}
	}
	return up.UpgradeCmd(name)
}

// removeCmdFor mirrors upgradeCmdFor for the interactive remove path.
func removeCmdFor(mgr manager.Manager, rm manager.Remover, name string) *exec.Cmd {
	if ni, ok := mgr.(manager.NonInteractiveRemover); ok {
		if cmd := ni.RemoveCmdYes(name); cmd != nil {
			return cmd
		}
	}
	return rm.RemoveCmd(name)
}

// deepRemoveCmdFor mirrors the helpers for the "remove + orphan deps" path.
func deepRemoveCmdFor(mgr manager.Manager, dr manager.DeepRemover, name string) *exec.Cmd {
	if ni, ok := mgr.(manager.NonInteractiveDeepRemover); ok {
		if cmd := ni.RemoveCmdWithDepsYes(name); cmd != nil {
			return cmd
		}
	}
	return dr.RemoveCmdWithDeps(name)
}

// installCmdFor mirrors the helpers for install (used by the search-install flow).
func installCmdFor(mgr manager.Manager, inst manager.Installer, name string) *exec.Cmd {
	if ni, ok := mgr.(manager.NonInteractiveInstaller); ok {
		if cmd := ni.InstallCmdYes(name); cmd != nil {
			return cmd
		}
	}
	return inst.InstallCmd(name)
}

// isPrivilegedSource flags managers whose Install/Upgrade/Remove commands
// are wrapped in sudo by internal/manager/privileged_unix.go. The TUI uses
// this to render the password input inside the confirm modal and to forward
// the captured password to sudo via stdin. Covers every manager whose *Cmd
// methods call privilegedCmd, plus Chocolatey, which needs an elevated Windows
// terminal (privilegedCmd is a pass-through there, so the modal shows a hint).
func isPrivilegedSource(source model.Source) bool {
	switch source {
	case model.SourceApt, model.SourceDnf, model.SourcePacman, model.SourceAUR,
		model.SourceSnap, model.SourceApk, model.SourceXbps, model.SourceChocolatey,
		model.SourceMacPorts, model.SourcePortage, model.SourcePkg, model.SourcePkgsrc:
		return true
	default:
		return false
	}
}

// --- Remove flow ---

func (m *Model) removeDetailPackage() tea.Cmd {
	pkg := m.detailPkg

	mgr := manager.BySource(pkg.Source)
	if mgr == nil {
		m.statusMsg = fmt.Sprintf("manager not found for %s", pkg.Source)
		return nil
	}
	if !mgr.Available() {
		m.statusMsg = fmt.Sprintf("%s is not available", pkg.Source)
		return nil
	}

	remover, ok := mgr.(manager.Remover)
	if !ok {
		m.statusMsg = "this package manager does not support removing packages"
		return nil
	}

	cmd := removeCmdFor(mgr, remover, pkg.Name)
	req := &removeRequest{
		pkg:        pkg,
		cmd:        cmd,
		cmdStr:     strings.Join(cmd.Args, " "),
		privileged: isPrivilegedSource(pkg.Source),
	}

	if deep, ok := mgr.(manager.DeepRemover); ok {
		deepCmd := deepRemoveCmdFor(mgr, deep, pkg.Name)
		req.deepCmd = deepCmd
		req.deepCmdStr = strings.Join(deepCmd.Args, " ")
	}

	m.pendingRemove = req
	m.removeMode = 0
	return m.openConfirm(ModalConfirmRemove, usesSudo(cmd))
}

func (m *Model) executeRemove() tea.Cmd {
	if m.pendingRemove == nil {
		return nil
	}
	req := *m.pendingRemove

	// Use deep remove command if that mode was selected
	if m.removeMode == 1 && req.deepCmd != nil {
		req.cmd = req.deepCmd
		req.cmdStr = req.deepCmdStr
	}

	if usesSudo(req.cmd) {
		req.password = m.passwordInput.Value()
	}

	m.pendingRemove = nil
	m.passwordInput.SetValue("")
	m.passwordInput.Blur()
	if m.upgradeInFlight || m.removeInFlight {
		m.opQueue = append(m.opQueue, queuedOp{isRemove: true, remove: req})
		m.statusMsg = fmt.Sprintf("queued removal of %s (Q to view)", req.pkg.Name)
		return nil
	}
	return m.startRemove(req)
}

// startRemove marks a removal in flight and runs it.
func (m *Model) startRemove(req removeRequest) tea.Cmd {
	m.removeInFlight = true
	m.removingPkgName = req.pkg.Name
	m.removeNotifMsg = fmt.Sprintf("removing %s...", req.pkg.Name)
	m.removeNotifErr = false
	return tea.Batch(m.spinner.Tick, m.runRemoveRequest(req))
}

func (m *Model) runRemoveRequest(req removeRequest) tea.Cmd {
	ctx, cancel := context.WithCancel(context.Background())
	m.removeCancel = cancel
	ctxCmd := exec.CommandContext(ctx, req.cmd.Args[0], req.cmd.Args[1:]...)
	ctxCmd.Dir = req.cmd.Dir
	ctxCmd.Env = req.cmd.Env
	return func() tea.Msg {
		defer cancel()
		if req.password != "" {
			ctxCmd.Stdin = strings.NewReader(req.password + "\n")
			req.password = ""
		}
		out, err := ctxCmd.CombinedOutput()
		if err != nil {
			msg := extractErrorLines(string(out))
			if msg != "" {
				err = fmt.Errorf("%w: %s", err, msg)
			}
		}
		return removeResultMsg{pkg: req.pkg, err: err}
	}
}

func (m *Model) cancelRemoveConfirm() {
	m.pendingRemove = nil
	m.removeMode = 0
	m.passwordInput.SetValue("")
	m.passwordInput.Blur()
	m.statusMsg = "remove cancelled"
}

// removeConfirmBody renders the confirm-remove modal body: optional
// DeepRemover mode selector, orphaned-deps preview + conflicts, command
// preview, optional password field, and Yes/No buttons with focus highlight
// driven by m.confirmFocus / m.removeMode.
func removeConfirmBody(m *Model) string {
	req := m.pendingRemove
	if req == nil {
		return ""
	}

	var b strings.Builder
	b.WriteString(StyleNormal.Render(fmt.Sprintf("Remove %s (%s)?", req.pkg.Name, sourceLabel(req.pkg.Source))))
	b.WriteString("\n")

	// RequiredBy warning
	if len(req.pkg.RequiredBy) > 0 {
		warnStyle := lipgloss.NewStyle().Foreground(ColorYellow)
		reqList := truncateToWidth(strings.Join(req.pkg.RequiredBy, ", "), 60)
		b.WriteString("\n" + warnStyle.Render("⚠ required by: "+reqList))
		b.WriteString("\n")
	}

	// Mode selector (DeepRemover only)
	if req.deepCmd != nil {
		b.WriteString("\n")

		modeStyle0 := StyleNormal
		modeStyle1 := StyleNormal
		if m.removeMode == 0 {
			modeStyle0 = lipgloss.NewStyle().Foreground(ColorCyan).Bold(true)
		} else {
			modeStyle1 = lipgloss.NewStyle().Foreground(ColorCyan).Bold(true)
		}

		prefix0 := "  "
		prefix1 := "  "
		if m.removeMode == 0 {
			prefix0 = "› "
		} else {
			prefix1 = "› "
		}

		b.WriteString(modeStyle0.Render(prefix0 + removeOnly))
		b.WriteString("\n")
		b.WriteString(modeStyle1.Render(prefix1 + removeWithDeps))
		b.WriteString("\n")

		// Show orphaned deps when deep remove selected
		if m.removeMode == 1 && len(req.pkg.DependsOn) > 0 {
			b.WriteString("\n")
			b.WriteString(StyleDim.Render("orphaned deps to remove:"))
			b.WriteString("\n")
			depStyle := lipgloss.NewStyle().Foreground(ColorSubtext)
			depList := truncateToWidth(strings.Join(req.pkg.DependsOn, ", "), 60)
			b.WriteString(depStyle.Render("  " + depList))
			b.WriteString("\n")

			// Flag deps still required by other packages
			var conflicts []string
			for _, dep := range req.pkg.DependsOn {
				for _, p := range m.allPkgs {
					if p.Name == dep && len(p.RequiredBy) > 0 {
						others := filterOut(p.RequiredBy, req.pkg.Name)
						if len(others) > 0 {
							conflicts = append(conflicts, fmt.Sprintf("%s is required by: %s", dep, strings.Join(others, ", ")))
						}
					}
				}
			}
			if len(conflicts) > 0 {
				warnStyle := lipgloss.NewStyle().Foreground(ColorYellow)
				for _, c := range conflicts {
					c = truncateToWidth(c, 60)
					b.WriteString("\n" + warnStyle.Render("⚠ "+c))
				}
				b.WriteString("\n")
			}
		}
	}

	// Command preview
	cmdStr := req.cmdStr
	if m.removeMode == 1 && req.deepCmdStr != "" {
		cmdStr = req.deepCmdStr
	}
	b.WriteString("\n")
	b.WriteString(StyleDim.Render("command:"))
	b.WriteString("\n")
	cmdStyle := lipgloss.NewStyle().Foreground(ColorCyan)
	b.WriteString(cmdStyle.Render(cmdStr))
	b.WriteString("\n")

	b.WriteString(m.passwordField())
	if req.privileged && !usesSudo(req.cmd) {
		b.WriteString("\n" + lipgloss.NewStyle().Foreground(ColorYellow).Render("requires an elevated terminal"))
		b.WriteString("\n")
	}
	b.WriteString("\n" + m.confirmButtons())
	return b.String()
}

func renderOpNotification(msg string, isErr, inFlight bool, opLabel, spinnerView string) string {
	icon := " ✓ "
	color := ColorGreen
	label := "DONE"
	if isErr {
		icon = " ✗ "
		color = ColorRed
		label = "FAIL"
	} else if inFlight {
		icon = " " + spinnerView + " "
		color = ColorCyan
		label = opLabel
	}
	badge := lipgloss.NewStyle().
		Background(color).
		Foreground(ColorBase).
		Bold(true).
		Render(" " + label + " ")
	msgStyle := lipgloss.NewStyle().Foreground(color)
	return badge + icon + msgStyle.Render(msg)
}

func gerund(op string) string {
	if op == "" {
		return "upgrading"
	}
	if strings.HasSuffix(op, "e") {
		return op[:len(op)-1] + "ing"
	}
	return op + "ing"
}

func pastTense(op string) string {
	if op == "" {
		return "upgraded"
	}
	if strings.HasSuffix(op, "e") {
		return op + "d"
	}
	return op + "ed"
}

func filterOut(items []string, exclude string) []string {
	var result []string
	for _, s := range items {
		if s != exclude {
			result = append(result, s)
		}
	}
	return result
}
