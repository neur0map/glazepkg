//go:build !windows

package manager

import (
	"os"
	"path/filepath"
	"testing"
)

// pacman and brew exit 1 when nothing matches. That was reported as "couldn't
// reach pacman (check your connection)".
func TestASearchThatFindsNothingIsNoFailure(t *testing.T) {
	for _, c := range []struct {
		bin, says string
		search    func(string) (int, error)
		fails     bool
	}{
		{"pacman", "", found(&Pacman{}), false},
		{"pacman", "error: failed to initialize alpm library", found(&Pacman{}), true},
		{"brew", `Error: No formulae or casks found for "frefox".`, found(&Brew{}), false},
		{"brew", `Error: No formulae or casks found for "frefox".`, found(&BrewCask{}), false},
		{"brew", "curl: (6) Could not resolve host", found(&Brew{}), true},
	} {
		dir := t.TempDir()
		script := "#!/bin/sh\n[ -z '" + c.says + "' ] || echo '" + c.says + "' >&2\nexit 1\n"
		if err := os.WriteFile(filepath.Join(dir, c.bin), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", dir)
		if n, err := c.search("frefox"); n != 0 || (err != nil) != c.fails {
			t.Errorf("%s saying %q: %d results, error %v", c.bin, c.says, n, err)
		}
	}
}

func found(m Searcher) func(string) (int, error) {
	return func(query string) (int, error) {
		pkgs, err := m.Search(query)
		return len(pkgs), err
	}
}
