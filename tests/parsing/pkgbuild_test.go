package parsing

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// An AUR helper keeps the folder between versions and reuses a file it already
// has, so a download without the version in its name fails the next checksum (#80).
func TestPKGBUILDDownloadsCarryTheVersion(t *testing.T) {
	raw, err := os.ReadFile("../../.github/templates/PKGBUILD")
	if err != nil {
		t.Fatal(err)
	}
	sources := regexp.MustCompile(`(?m)^source_(\w+)=\("(.*)"\)$`).FindAllStringSubmatch(string(raw), -1)
	if len(sources) != 2 {
		t.Fatalf("found %d sources, want one for each of 2 architectures", len(sources))
	}
	for _, s := range sources {
		name, _, _ := strings.Cut(s[2], "::")
		if want := "${pkgname}-${pkgver}-" + s[1]; name != want {
			t.Errorf("%s is saved as %q, want %q", s[1], name, want)
		}
	}
}
