package manager

import (
	"fmt"
	"testing"
)

// TestWingetParseTextOutputContinuousSeparator verifies that WinGet
// packages are parsed when the table uses a continuous dash separator.
func TestWingetParseTextOutputContinuousSeparator(t *testing.T) {
	header := fmt.Sprintf("%-35s%-30s%-16s%-12s%s",
		"Name", "Id", "Version", "Available", "Source")

	row := fmt.Sprintf("%-35s%-30s%-16s%-12s%s",
		"Alacritty", "Alacritty.Alacritty", "0.17.0", "", "winget")

	input := header + "\n" +
		"------------------------------------------------------------\n" +
		row + "\n"

	pkgs := (&Winget{}).parseTextOutput(input)

	if len(pkgs) != 1 {
		t.Fatalf("expected 1 package, got %d", len(pkgs))
	}

	if pkgs[0].Name != "Alacritty" ||
		pkgs[0].Version != "0.17.0" {
		t.Errorf("unexpected package: %+v", pkgs[0])
	}
}

// ── wingetIsSep ──────────────────────────────────────────────────────────────

func TestWingetIsSep(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"---  ---  ---", true},
		{"--------------------  --------------------  ---------  ---------  ------", true},
		{"-", true},
		{"", false},
		{"Name  Id  Version", false},
		{"Git   Git.Git  2.44.0", false},
		{"   ", false},
		{"--  -- x", false},
		{"  --  --  --  ", true}, // leading/trailing spaces are fine; space is an allowed character
	}

	for _, tt := range tests {
		got := wingetIsSep(tt.input)
		if got != tt.want {
			t.Errorf("wingetIsSep(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

// ── wingetColumns ────────────────────────────────────────────────────────────

func TestWingetColumns(t *testing.T) {
	tests := []struct {
		sep  string
		want []int
	}{
		{
			"----  -------  --------",
			[]int{0, 6, 15},
		},
		{
			"-  -  -",
			[]int{0, 3, 6},
		},
		{
			"--------------------  --------------------  ---------  ---------  ------",
			[]int{0, 22, 44, 55, 66},
		},
		// Single column
		{"------", []int{0}},
	}
	for _, tt := range tests {
		got := wingetColumns(tt.sep)
		if len(got) != len(tt.want) {
			t.Errorf("wingetColumns(%q) = %v, want %v", tt.sep, got, tt.want)
			continue
		}
		for i := range tt.want {
			if got[i] != tt.want[i] {
				t.Errorf("wingetColumns(%q)[%d] = %d, want %d", tt.sep, i, got[i], tt.want[i])
			}
		}
	}
}

func TestWingetColumnsIndented(t *testing.T) {
	// Scoop uses indented separators; raw separator (after trim) is still parsed correctly
	sep := "----  -------  ------"
	got := wingetColumns(sep)
	if len(got) == 0 || got[0] != 0 {
		t.Errorf("expected first column at 0, got %v", got)
	}
}

// ── wingetExtract ────────────────────────────────────────────────────────────

func TestWingetExtract(t *testing.T) {
	sep := "--------------------  --------------------  ---------  ---------  ------"
	starts := wingetColumns(sep)

	tests := []struct {
		line   string
		col    int
		expect string
	}{
		{"Git                   Git.Git               2.44.0     2.45.0     winget", 0, "Git"},
		{"Git                   Git.Git               2.44.0     2.45.0     winget", 1, "Git.Git"},
		{"Git                   Git.Git               2.44.0     2.45.0     winget", 2, "2.44.0"},
		{"Git                   Git.Git               2.44.0     2.45.0     winget", 3, "2.45.0"},
		{"Git                   Git.Git               2.44.0     2.45.0     winget", 4, "winget"},
	}
	for _, tt := range tests {
		fields := wingetExtract(tt.line, starts)
		if tt.col >= len(fields) {
			t.Errorf("line %q: col %d out of range (got %d fields)", tt.line, tt.col, len(fields))
			continue
		}
		if fields[tt.col] != tt.expect {
			t.Errorf("col %d: got %q, want %q", tt.col, fields[tt.col], tt.expect)
		}
	}
}

func TestWingetExtractMultiWordName(t *testing.T) {
	sep := "----------------------------------------  ------------------------------------  ---------------  ---------------  ------"
	starts := wingetColumns(sep)
	line := "7-Zip 24.09 (x64)                         7zip.7zip                             24.09            24.09.1          winget"
	fields := wingetExtract(line, starts)
	if fields[0] != "7-Zip 24.09 (x64)" {
		t.Errorf("name = %q, want %q", fields[0], "7-Zip 24.09 (x64)")
	}
	if fields[2] != "24.09" {
		t.Errorf("version = %q, want %q", fields[2], "24.09")
	}
	if fields[3] != "24.09.1" {
		t.Errorf("available = %q, want %q", fields[3], "24.09.1")
	}
}

func TestWingetExtractShortLineNoPanic(t *testing.T) {
	starts := []int{0, 10, 25, 40}
	line := "ShortApp  1.0"
	fields := wingetExtract(line, starts)
	if fields[0] != "ShortApp" {
		t.Errorf("fields[0] = %q, want %q", fields[0], "ShortApp")
	}
	for i := 2; i < len(fields); i++ {
		if fields[i] != "" {
			t.Errorf("fields[%d] = %q, want empty string", i, fields[i])
		}
	}
}

// ── parseTextOutput ──────────────────────────────────────────────────────────

func TestWingetParseTextOutput(t *testing.T) {
	w := &Winget{}
	input := "Name                    Id                      Version    Available  Source\n" +
		"----------------------  ----------------------  ---------  ---------  ------\n" +
		"Git                     Git.Git                 2.44.0     2.45.0     winget\n" +
		"Mozilla Firefox         Mozilla.Firefox         121.0                 winget\n" +
		"7-Zip 24.09 (x64)       7zip.7zip               24.09                 winget\n"

	pkgs := w.parseTextOutput(input)
	if len(pkgs) != 3 {
		t.Fatalf("expected 3 packages, got %d: %v", len(pkgs), pkgs)
	}

	tests := []struct{ name, version string }{
		{"Git", "2.44.0"},
		{"Mozilla Firefox", "121.0"},
		{"7-Zip 24.09 (x64)", "24.09"},
	}
	for i, tt := range tests {
		if pkgs[i].Name != tt.name {
			t.Errorf("[%d] Name = %q, want %q", i, pkgs[i].Name, tt.name)
		}
		if pkgs[i].Version != tt.version {
			t.Errorf("[%d] Version = %q, want %q", i, pkgs[i].Version, tt.version)
		}
	}
}

func TestWingetParseTextOutputEmptyVersion(t *testing.T) {
	w := &Winget{}
	// Package with no version in the column should get "unknown"
	input := "Name        Id          Version\n" +
		"----------  ----------  -------\n" +
		"NoVersion   no.version          \n"

	pkgs := w.parseTextOutput(input)
	if len(pkgs) != 1 {
		t.Fatalf("expected 1 package, got %d", len(pkgs))
	}
	if pkgs[0].Version != "unknown" {
		t.Errorf("Version = %q, want %q", pkgs[0].Version, "unknown")
	}
}

func TestWingetParseTextOutputNoSeparator(t *testing.T) {
	w := &Winget{}
	// No separator line → no packages parsed
	input := "Git Git.Git 2.44.0\nFirefox Mozilla.Firefox 121.0\n"
	pkgs := w.parseTextOutput(input)
	if len(pkgs) != 0 {
		t.Errorf("expected 0 packages without separator, got %d", len(pkgs))
	}
}

// ── parseUpgradeOutput ───────────────────────────────────────────────────────

func TestWingetParseUpgradeOutput(t *testing.T) {
	w := &Winget{}
	input := "Name              Id               Version    Available  Source\n" +
		"----------------  ---------------  ---------  ---------  ------\n" +
		"Git               Git.Git          2.44.0     2.45.0     winget\n" +
		"Mozilla Firefox   Mozilla.Firefox  121.0      122.0      winget\n" +
		"\n" +
		"2 upgrades available.\n"

	updates := w.parseUpgradeOutput(input)
	if len(updates) != 2 {
		t.Fatalf("expected 2 updates, got %d: %v", len(updates), updates)
	}
	if updates["Git"] != "2.45.0" {
		t.Errorf("Git update = %q, want %q", updates["Git"], "2.45.0")
	}
	if updates["Mozilla Firefox"] != "122.0" {
		t.Errorf("Mozilla Firefox update = %q, want %q", updates["Mozilla Firefox"], "122.0")
	}
}

func TestWingetParseUpgradeOutputNoUpdates(t *testing.T) {
	w := &Winget{}
	// When there are no upgrades, winget prints a plain message with no table
	input := "No applicable upgrades were found.\n"
	updates := w.parseUpgradeOutput(input)
	if len(updates) != 0 {
		t.Errorf("expected 0 updates, got %d: %v", len(updates), updates)
	}
}

func TestWingetParseUpgradeOutputEmptyTable(t *testing.T) {
	w := &Winget{}
	// Table present but no data rows (all packages up to date)
	input := "Name  Id  Version  Available  Source\n" +
		"----  --  -------  ---------  ------\n"
	updates := w.parseUpgradeOutput(input)
	if len(updates) != 0 {
		t.Errorf("expected 0 updates for empty table, got %d: %v", len(updates), updates)
	}
}

// ── current winget tables ────────────────────────────────────────────────────

// What winget 1.29 prints: progress frames before the header, one unbroken
// separator, CRLF, and long names shortened with "…".
const wingetCurrentList = "\r   - \r   \\ \r                    \r" +
	"Name             Id                  Version Available Source\r\n" +
	"------------------------------------------------------------\r\n" +
	"Git              Git.Git             2.44.0  2.45.0    winget\r\n" +
	"Microsoft Visua… Microsoft.VCRedist… 14.38             winget\r\n" +
	"Local Thing      ARP\\Local           1.0                     \r\n"

func TestWingetListCurrentFormat(t *testing.T) {
	pkgs := (&Winget{}).parseTextOutput(wingetCurrentList)
	want := [][3]string{
		{"Git", "2.44.0", "winget"},
		{"Microsoft Visua…", "14.38", "winget"},
		{"Local Thing", "1.0", ""},
	}
	if len(pkgs) != len(want) {
		t.Fatalf("got %d packages, want %d: %v", len(pkgs), len(want), pkgs)
	}
	for i, w := range want {
		if got := [3]string{pkgs[i].Name, pkgs[i].Version, pkgs[i].Repository}; got != w {
			t.Errorf("[%d] = %q, want %q", i, got, w)
		}
	}
}

func TestWingetListWithoutSourceColumn(t *testing.T) {
	pkgs := (&Winget{}).parseTextOutput("Name Id      Version Available\n" +
		"------------------------------\n" +
		"Git  Git.Git 2.44.0  2.45.0\n")
	if len(pkgs) != 1 || pkgs[0].Version != "2.44.0" || pkgs[0].Repository != "" {
		t.Errorf("got %+v", pkgs)
	}
}

func TestWingetUpgradeCurrentFormat(t *testing.T) {
	updates := (&Winget{}).parseUpgradeOutput("Name   Id        Version  Verfügbar Quelle\n" +
		"-------------------------------------------\n" +
		"Git    Git.Git   2.44.0   2.45.0    winget\n" +
		"1 upgrades available.\n\n" +
		"The following packages need explicit targeting for upgrade:\n" +
		"Name     Id              Version Available Source\n" +
		"-------------------------------------------------\n" +
		"Discord  Discord.Discord 1.0.1   1.0.2     winget\n")
	if len(updates) != 2 || updates["Git"] != "2.45.0" || updates["Discord"] != "1.0.2" {
		t.Errorf("got %v", updates)
	}
}

func TestWingetSearchCurrentFormat(t *testing.T) {
	pkgs := (&Winget{}).parseSearchOutput("Name Id      Version Source\n" +
		"---------------------------\n" +
		"Git  Git.Git 2.45.0  winget\n")
	if len(pkgs) != 1 || pkgs[0].Name != "Git" || pkgs[0].Version != "2.45.0" {
		t.Errorf("got %+v", pkgs)
	}
}
