package manager

import (
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/neur0map/glazepkg/internal/model"
)

// Winget manages packages via the Windows Package Manager (winget).
type Winget struct{}

func (w *Winget) Name() model.Source { return model.SourceWinget }

func (w *Winget) Available() bool {
	return runtime.GOOS == "windows" && commandExists("winget")
}

// Scan lists all installed packages. winget has no JSON output for list, so
// the text table is the only source.
func (w *Winget) Scan() ([]model.Package, error) {
	out, err := exec.Command("winget", "list",
		"--accept-source-agreements", // without this winget blocks on an interactive EULA prompt
	).Output()
	if err != nil {
		return nil, err
	}
	return w.parseTextOutput(string(out)), nil
}

// parseTextOutput parses the `winget list` table:
//
//	Name                  Id                    Version    Available  Source
//	----------------------------------------------------------------------
//	Git                   Git.Git               2.44.0     2.45.0     winget
//
// winget leaves out columns that are empty for every row.
func (w *Winget) parseTextOutput(s string) []model.Package {
	header, rows := wingetTable(s)
	last := len(header) - 1
	hasSource := last > 2 && header[last] != "Available"
	var pkgs []model.Package
	for _, fields := range rows {
		if len(fields) < 3 || fields[0] == "" {
			continue
		}
		v := fields[2]
		if v == "" {
			v = "unknown"
		}
		pkg := model.Package{
			Name:        fields[0],
			Version:     v,
			Source:      model.SourceWinget,
			InstalledAt: time.Now(),
		}
		if hasSource {
			pkg.Repository = fields[last]
		}
		pkgs = append(pkgs, pkg)
	}
	return pkgs
}

// CheckUpdates runs `winget upgrade` and returns available version per package name.
func (w *Winget) CheckUpdates(_ []model.Package) map[string]string {
	out, err := exec.Command("winget", "upgrade",
		"--include-unknown",          // show packages whose current version winget doesn't recognise
		"--accept-source-agreements", // same as Scan: prevents interactive blocking
	).Output()
	if err != nil || len(out) == 0 {
		return nil
	}
	return w.parseUpgradeOutput(string(out))
}

// parseUpgradeOutput parses `winget upgrade` text output into a name→latestVersion map.
func (w *Winget) parseUpgradeOutput(s string) map[string]string {
	updates := make(map[string]string)
	_, rows := wingetTable(s)
	for _, fields := range rows {
		// Columns: Name, Id, Version, Available, Source
		if len(fields) < 4 || fields[0] == "" || fields[3] == "" {
			continue
		}
		updates[fields[0]] = fields[3]
	}
	return updates
}

// wingetTable splits winget's fixed-width tables into header and row fields.
// Current winget draws one unbroken line of dashes under the header, so the
// columns come from the header's words there; the words are translated, so
// they are not matched by name.
func wingetTable(s string) (header []string, rows [][]string) {
	var starts []int
	prev := ""
	for _, line := range strings.Split(s, "\n") {
		// Progress frames end in \r and share a line with the header.
		line = strings.TrimRight(line, "\r")
		line = line[strings.LastIndexByte(line, '\r')+1:]
		if wingetIsSep(line) {
			if starts = wingetColumns(line); len(starts) < 2 {
				starts = wingetWordStarts(prev)
			}
			header = wingetExtract(prev, starts)
		} else if strings.TrimSpace(line) == "" {
			starts = nil // the table ends; upgrade can print a second one
		} else if starts != nil {
			rows = append(rows, wingetExtract(line, starts))
		}
		prev = line
	}
	return header, rows
}

// wingetWordStarts returns the rune position of every word in a header line.
func wingetWordStarts(header string) []int {
	var starts []int
	prev := ' '
	for i, c := range []rune(header) {
		if c != ' ' && prev == ' ' {
			starts = append(starts, i)
		}
		prev = c
	}
	return starts
}

// wingetIsSep returns true for winget column separator lines (only dashes and spaces).
func wingetIsSep(line string) bool {
	if line == "" {
		return false
	}
	hasDash := false
	for _, c := range line {
		switch c {
		case '-':
			hasDash = true
		case ' ':
		default:
			return false
		}
	}
	return hasDash
}

// wingetColumns derives column start positions from a separator line.
// Column widths vary with content, so positions can't be hardcoded.
func wingetColumns(sep string) []int {
	var starts []int
	prev := byte(' ')
	for i := 0; i < len(sep); i++ {
		c := sep[i]
		if c == '-' && prev == ' ' {
			starts = append(starts, i)
		}
		prev = c
	}
	return starts
}

// wingetExtract extracts trimmed field values from a fixed-width-column line.
// Positions count runes, so a shortened name ending in "…" keeps its row aligned.
// ponytail: double-width (CJK) names still shift a row; measure cells if reported.
func wingetExtract(line string, starts []int) []string {
	runes := []rune(line)
	fields := make([]string, len(starts))
	for i, start := range starts {
		end := len(runes)
		if i+1 < len(starts) && starts[i+1] < end {
			end = starts[i+1]
		}
		if start < end {
			fields[i] = strings.TrimSpace(string(runes[start:end]))
		}
	}
	return fields
}

func (w *Winget) UpgradeCmd(name string) *exec.Cmd {
	return exec.Command("winget", "upgrade",
		"--name", name,
		"--exact",
		"--accept-source-agreements",
		"--accept-package-agreements",
		"--disable-interactivity",
	)
}

func (w *Winget) RemoveCmd(name string) *exec.Cmd {
	return exec.Command("winget", "uninstall",
		"--name", name,
		"--exact",
		"--disable-interactivity",
	)
}

func (w *Winget) Search(query string) ([]model.Package, error) {
	// Run: winget search query --disable-interactivity --accept-source-agreements
	out, err := exec.Command("winget", "search", query,
		"--disable-interactivity",
		"--accept-source-agreements",
	).Output()
	if err != nil {
		return nil, nil
	}
	return w.parseSearchOutput(string(out)), nil
}

func (w *Winget) parseSearchOutput(s string) []model.Package {
	var pkgs []model.Package
	_, rows := wingetTable(s)
	for _, fields := range rows {
		// Columns: Name, Id, Version, [Match], Source
		if len(fields) < 3 || fields[0] == "" {
			continue
		}
		pkgs = append(pkgs, model.Package{
			Name:    fields[0],
			Version: fields[2],
			Source:  model.SourceWinget,
		})
	}
	return pkgs
}

func (w *Winget) Describe(pkgs []model.Package) map[string]string {
	descs := make(map[string]string)
	for _, pkg := range pkgs {
		out, err := exec.Command("winget", "show", pkg.Name,
			"--accept-source-agreements",
			"--disable-interactivity",
		).Output()
		if err != nil {
			continue
		}
		// winget show output contains a line like:
		// Description: Some description here
		for _, line := range strings.Split(string(out), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "Description:") {
				desc := strings.TrimSpace(strings.TrimPrefix(trimmed, "Description:"))
				if desc != "" {
					descs[pkg.Name] = desc
				}
				break
			}
		}
	}
	return descs
}

func (w *Winget) InstallCmd(name string) *exec.Cmd {
	return exec.Command("winget", "install",
		"--name", name,
		"--exact",
		"--accept-source-agreements",
		"--accept-package-agreements",
		"--disable-interactivity",
	)
}
