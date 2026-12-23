package cli

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"

	"github.com/neur0map/glazepkg/internal/manager"
	"github.com/neur0map/glazepkg/internal/model"
)

func upgradeFakeMgrs() []manager.Manager {
	return []manager.Manager{
		&fakeManager{
			name: model.SourcePacman, available: true,
			scanFn: func() ([]model.Package, error) {
				return []model.Package{
					fakePackage("git", "2.43", model.SourcePacman),
					fakePackage("vim", "9.0", model.SourcePacman),
				}, nil
			},
			upgradeCmdFn: func(name string) *exec.Cmd {
				return exec.Command("/bin/true", "upgrade", name)
			},
		},
		&fakeManager{
			name: model.SourceBrew, available: true,
			scanFn: func() ([]model.Package, error) {
				return []model.Package{fakePackage("git", "2.43", model.SourceBrew)}, nil
			},
			upgradeCmdFn: func(name string) *exec.Cmd {
				return exec.Command("/bin/true", "upgrade", name)
			},
		},
	}
}

func TestUpgradeAllNoBulkManagers(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	var out, errOut bytes.Buffer
	// The fakes expose no bulk-upgrade command, so "upgrade everything" has
	// nothing to run and reports a clean no-op.
	code := Dispatch([]string{"upgrade"}, upgradeFakeMgrs(), "test", &out, &errOut, nil)
	if code != ExitOK {
		t.Errorf("exit %d, want %d", code, ExitOK)
	}
	if !strings.Contains(errOut.String(), "bulk upgrade") {
		t.Errorf("stderr = %q, want a bulk-upgrade notice", errOut.String())
	}
}

func TestUpgradeAllExecutes(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	var ran []string
	bulk := &fakeManager{
		name: model.SourcePacman, available: true,
		upgradeAllCmdFn: func(yes bool) *exec.Cmd {
			ran = append(ran, "pacman")
			return exec.Command("/bin/true", "-Syu")
		},
	}
	var out, errOut bytes.Buffer
	code := Dispatch([]string{"upgrade", "--yes", "--quiet"}, []manager.Manager{bulk}, "test", &out, &errOut, nil)
	if code != ExitOK {
		t.Fatalf("exit %d, stderr=%q", code, errOut.String())
	}
	if len(ran) == 0 {
		t.Error("expected the bulk upgrade command to be built and run")
	}
}

func TestUpgradeNotInstalled(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	var out, errOut bytes.Buffer
	code := Dispatch([]string{"upgrade", "nonexistent", "--yes", "--quiet"}, upgradeFakeMgrs(), "test", &out, &errOut, nil)
	if code != ExitNegative {
		t.Errorf("exit %d, want %d", code, ExitNegative)
	}
}

func TestUpgradeAmbiguous(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	// git is installed in both pacman and brew.
	var out, errOut bytes.Buffer
	code := Dispatch([]string{"upgrade", "git", "--yes", "--quiet"}, upgradeFakeMgrs(), "test", &out, &errOut, nil)
	if code != ExitAmbiguous {
		t.Errorf("exit %d, want %d (stderr=%q)", code, ExitAmbiguous, errOut.String())
	}
}

func TestUpgradeExplicitManagerYes(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	var out, errOut bytes.Buffer
	code := Dispatch([]string{"upgrade", "git", "--manager", "brew", "--yes", "--quiet"}, upgradeFakeMgrs(), "test", &out, &errOut, nil)
	if code != ExitOK {
		t.Fatalf("exit %d, stderr=%q", code, errOut.String())
	}
}

func TestUpgradeDryRun(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	var out, errOut bytes.Buffer
	code := Dispatch([]string{"upgrade", "vim", "--dry-run"}, upgradeFakeMgrs(), "test", &out, &errOut, nil)
	if code != ExitOK {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(out.String(), "dry-run") {
		t.Errorf("dry-run notice missing: %q", out.String())
	}
}

func TestUpgradePromptNo(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	var out, errOut bytes.Buffer
	stdin := strings.NewReader("n\n")
	code := Dispatch([]string{"upgrade", "vim"}, upgradeFakeMgrs(), "test", &out, &errOut, stdin)
	if code != ExitOK {
		t.Fatalf("cancellation exit %d", code)
	}
	if !strings.Contains(errOut.String(), "cancelled") {
		t.Errorf("expected 'cancelled': %q", errOut.String())
	}
}

func TestUpgradePromptYesExecutes(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	var out, errOut bytes.Buffer
	stdin := strings.NewReader("y\n")
	code := Dispatch([]string{"upgrade", "vim", "--quiet"}, upgradeFakeMgrs(), "test", &out, &errOut, stdin)
	if code != ExitOK {
		t.Fatalf("exit %d, stderr=%q", code, errOut.String())
	}
}

func TestUpgradeUnsupportedManager(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	// Manager with scanFn returning a package but no upgradeCmdFn → not an Upgrader.
	noUpgrade := &fakeManager{
		name: model.SourcePacman, available: true,
		scanFn: func() ([]model.Package, error) {
			return []model.Package{fakePackage("hello", "1.0", model.SourcePacman)}, nil
		},
		// no upgradeCmdFn
	}
	// fakeManager implements UpgradeCmd via nil-guard returning nil — caught by
	// the "returned no upgrade command" check.
	var out, errOut bytes.Buffer
	code := Dispatch([]string{"upgrade", "hello", "--yes", "--quiet"}, []manager.Manager{noUpgrade}, "test", &out, &errOut, nil)
	if code != ExitErr {
		t.Errorf("exit %d, want %d (stderr=%q)", code, ExitErr, errOut.String())
	}
}

func TestUpgradeHelpExitsZero(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	var out, errOut bytes.Buffer
	code := Dispatch([]string{"upgrade", "--help"}, upgradeFakeMgrs(), "test", &out, &errOut, nil)
	if code != ExitOK {
		t.Errorf("exit %d, want %d", code, ExitOK)
	}
}

func TestUpgradeYesUsesNonInteractive(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	var capturedNI string
	var capturedInteractive string
	pacman := &fakeManager{
		name: model.SourcePacman, available: true,
		scanFn: func() ([]model.Package, error) {
			return []model.Package{fakePackage("vim", "9.0", model.SourcePacman)}, nil
		},
		upgradeCmdFn: func(name string) *exec.Cmd {
			capturedInteractive = name
			return exec.Command("/bin/true", "interactive", name)
		},
		upgradeCmdYesFn: func(name string) *exec.Cmd {
			capturedNI = name
			return exec.Command("/bin/true", "noninteractive", name)
		},
	}
	var out, errOut bytes.Buffer
	code := Dispatch([]string{"upgrade", "vim", "--yes", "--quiet"}, []manager.Manager{pacman}, "test", &out, &errOut, nil)
	if code != ExitOK {
		t.Fatalf("exit %d, stderr=%q", code, errOut.String())
	}
	if capturedNI != "vim" {
		t.Errorf("expected non-interactive variant to be called with vim, got %q", capturedNI)
	}
	if capturedInteractive != "" {
		t.Errorf("expected interactive variant NOT to be called, but got %q", capturedInteractive)
	}
}

// staleScanVersion reports the version the scan cache still holds for name,
// or "" when the cache is gone or doesn't list it.
func staleScanVersion(name string, src model.Source) string {
	for _, p := range manager.LoadScanCache() {
		if p.Name == name && p.Source == src {
			return p.Version
		}
	}
	return ""
}

// An upgrade changes the installed version, so the scan cache must not keep
// serving the old one: gpk list would show it, and a later downgrade would
// record it as the version to restore.
func TestUpgradeDoesNotLeaveStaleVersionInScanCache(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	manager.SaveScanCache([]model.Package{fakePackage("foo", "1.0", model.SourcePacman)})
	mgrs := []manager.Manager{&fakeManager{
		name: model.SourcePacman, available: true,
		upgradeCmdFn: func(name string) *exec.Cmd { return exec.Command("/bin/true", "upgrade", name) },
	}}
	var out, errOut bytes.Buffer
	code := Dispatch([]string{"upgrade", "foo", "--manager", "pacman", "--yes", "--quiet"}, mgrs, "test", &out, &errOut, nil)
	if code != ExitOK {
		t.Fatalf("exit %d, stderr=%q", code, errOut.String())
	}
	if v := staleScanVersion("foo", model.SourcePacman); v != "" {
		t.Errorf("scan cache still lists foo at %q after it was upgraded", v)
	}
}

func TestUpgradeEventsDoNotLeaveStaleVersionInScanCache(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("GPK_PRIVILEGE", "")
	manager.SaveScanCache([]model.Package{fakePackage("foo", "1.0-1", model.SourcePacman)})
	mgrs := eventFakeMgrs(func(verb, name string) string { return "exit 0" })
	var out, errOut bytes.Buffer
	code := Dispatch([]string{"upgrade", "foo", "-m", "pacman", "--yes", "--events"}, mgrs, "test", &out, &errOut, nil)
	if code != ExitOK {
		t.Fatalf("exit %d, stderr=%q", code, errOut.String())
	}
	if v := staleScanVersion("foo", model.SourcePacman); v != "" {
		t.Errorf("scan cache still lists foo at %q after it was upgraded", v)
	}
}
