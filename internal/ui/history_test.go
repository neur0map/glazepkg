package ui

import (
	"context"
	"os"
	"testing"

	"github.com/neur0map/glazepkg/internal/model"
	"github.com/neur0map/glazepkg/internal/snapshot"
)

// TestMain keeps the tests away from the developer's own config and history.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "gpk-ui-test-")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_CONFIG_HOME", dir)
	os.Setenv("XDG_DATA_HOME", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// `gpk undo` reverses the newest entry, so what the TUI does has to be there.
func TestHistoryHoldsWhatTheTUIDid(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	m := listModel(t, 120, 40, 3)
	pkg := model.Package{Name: "tree", Version: "2.0", Source: model.SourcePacman}

	next, _ := m.Update(upgradeResultMsg{pkg: pkg, opLabel: "install"})
	next, _ = next.Update(removeResultMsg{pkg: pkg})
	next, _ = next.Update(removeResultMsg{pkg: pkg, err: context.Canceled})
	mm := next.(Model)
	m = &mm
	m.batchOpLabel = "remove"
	m.batchOps = []batchOp{{pkg: pkg}}
	m.handleBatchProgress(batchProgressMsg{name: "tree", status: "done"})

	var got []snapshot.HistoryOp
	for _, it := range snapshot.LoadHistory() {
		if it.Name != "tree" || it.Version != "2.0" || it.Group == 0 {
			t.Errorf("item %+v", it)
		}
		got = append(got, it.Op)
	}
	if len(got) != 3 || got[0] != snapshot.OpInstall || got[1] != snapshot.OpRemove || got[2] != snapshot.OpRemove {
		t.Errorf("history ops = %v, want install, remove, remove", got)
	}
}

func TestInstallSearchLeadsWithTheSystemManager(t *testing.T) {
	m := listModel(t, 120, 40, 3)
	m.searchInput.SetValue("ripgrep")
	m.mergeSearchResults([]model.Package{
		{Name: "ripgrep-aaa", Version: "9", Source: model.SourceNpm},
		{Name: "ripgrep-all", Version: "1", Source: model.SourcePacman},
		{Name: "ripgrep", Version: "99", Source: model.SourceNpm},
		{Name: "ripgrep", Version: "15", Source: model.SourcePacman},
	})
	want := []string{"ripgrep", "ripgrep-all", "ripgrep-aaa"}
	for i, g := range m.searchResults {
		if g.name != want[i] {
			t.Errorf("row %d is %s, want %s", i, g.name, want[i])
		}
	}
	if src := m.searchResults[0].entries[0].Source; src != model.SourcePacman {
		t.Errorf("enter would install from %s, want pacman", src)
	}
}
