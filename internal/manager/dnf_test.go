package manager

import (
	"slices"
	"testing"
)

func TestParseDnfSearchReadsBothGenerations(t *testing.T) {
	for name, out := range map[string]string{
		"dnf4": "Last metadata expiration check: 0:01:02 ago\n" +
			"=== Name Exactly Matched: ripgrep ===\n" +
			"ripgrep.x86_64 : Line oriented search tool\n",
		"dnf5": "Matched fields: name (exact)\n" +
			" ripgrep.x86_64\tLine oriented search tool\n" +
			"Matched fields: summary\n",
	} {
		got := ParseDnfSearch(out)
		if len(got) != 1 || got[0].Name != "ripgrep" || got[0].Description != "Line oriented search tool" {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

// dnf5's autoremove takes no package names, so both removals go through remove.
func TestDnfRemoveKeepsDependenciesUnlessAsked(t *testing.T) {
	d := &Dnf{}
	if args := d.RemoveCmd("tree").Args; !slices.Contains(args, "--noautoremove") {
		t.Errorf("plain remove takes dependencies along: %v", args)
	}
	args := d.RemoveCmdWithDeps("tree").Args
	if slices.Contains(args, "autoremove") || slices.Contains(args, "--noautoremove") {
		t.Errorf("remove with dependencies: %v", args)
	}
}
