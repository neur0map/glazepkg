package manager

import (
	"os"
	"path/filepath"
	"testing"
)

// ruff is a native binary inside a uv tool: listing it as local too would let
// a removal delete it under uv's feet.
func TestLocalScanLeavesUvToolsToUv(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("UV_TOOL_DIR", "")
	t.Setenv("PIPX_HOME", "")
	self, err := os.Executable() // any real executable will do
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(home, ".local", "bin")
	tool := filepath.Join(home, ".local", "share", "uv", "tools", "ruff", "bin")
	for _, dir := range []string{bin, tool} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{filepath.Join(tool, "ruff"), filepath.Join(bin, "mine")} {
		if err := os.WriteFile(f, data, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(tool, "ruff"), filepath.Join(bin, "ruff")); err != nil {
		t.Skip(err)
	}
	names := map[string]bool{}
	for _, p := range scanLocalBinaries(home, nil) {
		names[p.name] = true
	}
	if names["ruff"] || !names["mine"] {
		t.Errorf("local scan found %v, want mine and not ruff", names)
	}
}
