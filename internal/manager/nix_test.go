package manager

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// nix-env refuses a profile made by `nix profile`, and most systems keep the
// new CLI behind a flag, so its packages were neither listed nor removable.
func TestNixProfilePackagesAreListedAndRemoved(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell script")
	}
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	script := `#!/bin/sh
[ "$1" = --extra-experimental-features ] || exit 1
echo '{"elements":{"rg":{"storePaths":["/nix/store/abc-ripgrep-15.1.0"]}},"version":3}'
`
	if err := os.WriteFile(filepath.Join(bin, "nix"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	n := &Nix{}
	pkgs, err := n.Scan()
	if err != nil || len(pkgs) != 1 || pkgs[0].Name != "ripgrep" || pkgs[0].Version != "15.1.0" {
		t.Fatalf("scan = %+v, %v", pkgs, err)
	}
	if got := strings.Join(n.RemoveCmd("ripgrep").Args, " "); !strings.HasSuffix(got, "profile remove rg") {
		t.Errorf("remove = %q", got)
	}
	if got := strings.Join(n.RemoveCmd("hello").Args, " "); got != "nix-env -e hello" {
		t.Errorf("remove from nix-env = %q", got)
	}
}
