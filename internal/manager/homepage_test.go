package manager

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProjectPagePrefersTheSource(t *testing.T) {
	for _, c := range []struct {
		links []string
		want  string
	}{
		{[]string{"https://neovim.io", "https://github.com/neovim/neovim"}, "https://github.com/neovim/neovim"},
		{[]string{"git+https://github.com/prettier/prettier.git"}, "https://github.com/prettier/prettier"},
		{[]string{"https://someone@github.com/a/lazygit.git"}, "https://github.com/a/lazygit"},
		{[]string{"git://github.com/a/b"}, "https://github.com/a/b"},
		{[]string{"", "http://visidata.org/"}, "http://visidata.org"},
		{[]string{"javascript:alert(1)", "file:///etc/passwd", "a b"}, ""},
	} {
		if got := projectPage(c.links...); got != c.want {
			t.Errorf("%q: got %q, want %q", c.links, got, c.want)
		}
	}
}

func TestParseFields(t *testing.T) {
	pacman := "Repository      : extra\nName            : lazygit\nURL             : https://github.com/jesseduffield/lazygit\n" +
		"\nRepository      : extra\nName            : btop\nDescription     : A monitor: of resources\nURL             : https://github.com/aristocratos/btop\n"
	got := parseFields(pacman, "Name", "URL")
	if len(got) != 2 || got["btop"] != "https://github.com/aristocratos/btop" {
		t.Errorf("pacman: %v", got)
	}
	apt := "Package: jq\nDescription-en: x\n Homepage: not this\nHomepage: https://github.com/jqlang/jq\n"
	if got := parseFields(apt, "Package", "Homepage"); got["jq"] != "https://github.com/jqlang/jq" {
		t.Errorf("apt: %v", got)
	}
}

func TestPypiPages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/pypi/ruff/json" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(`{"info":{"home_page":"https://docs.astral.sh/ruff","project_urls":{"Repository":"https://github.com/astral-sh/ruff"}}}`))
	}))
	defer srv.Close()
	old := uvBaseURL
	uvBaseURL = srv.URL
	defer func() { uvBaseURL = old }()
	got := pypiPages([]string{"ruff", "gone"})
	if got["ruff"] != "https://github.com/astral-sh/ruff" || got["gone"] != "" {
		t.Errorf("%v", got)
	}
}
