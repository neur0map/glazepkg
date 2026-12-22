package cli

import (
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
)

func TestTruncateKeepsCharactersWhole(t *testing.T) {
	for _, s := range []string{"plain words here", "日本語の説明文です", "Éditeur évolué"} {
		got := truncate(s, 8)
		if !utf8.ValidString(got) || lipgloss.Width(got) > 8 {
			t.Errorf("truncate(%q) = %q", s, got)
		}
	}
	if got := truncate("été", 3); got != "été" {
		t.Errorf("text that fits was cut: %q", got)
	}
}
