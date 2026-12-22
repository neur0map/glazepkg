package manager

import (
	"slices"

	"github.com/neur0map/glazepkg/internal/model"
)

// Preference orders managers when a name lives in several and the user hasn't
// set their own preference: the OS/system managers resolve ahead of the
// language ecosystems, since a bare `gpk install ffmpeg` almost always means
// the system package, not a same-named library on PyPI or npm.
var Preference = []string{
	"pacman", "aur", "apt", "dnf", "xbps", "apk", "portage", "guix", "nix",
	"brew", "brew-cask", "flatpak", "snap", "macports", "pkgsrc", "pkg", "mas",
	"scoop", "chocolatey", "winget", "am",
	"go", "cargo", "npm", "pnpm", "bun", "pip", "pipx", "uv", "gem", "composer",
	"conda", "luarocks", "opam", "nuget", "dotnet-tool", "maven", "powershell",
	"mise", "aqua", "bin", "gvm", "quicklisp",
}

var firstLanguage = slices.Index(Preference, "go")

// PreferRank is src's place in Preference; unlisted managers come last.
func PreferRank(src model.Source) int {
	if i := slices.Index(Preference, string(src)); i >= 0 {
		return i
	}
	return len(Preference)
}

// SystemRank is 0 for a system manager and 1 for a language one, whose
// registries are full of look-alike names.
func SystemRank(src model.Source) int {
	if PreferRank(src) < firstLanguage {
		return 0
	}
	return 1
}
