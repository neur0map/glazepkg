package manager

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/neur0map/glazepkg/internal/model"
)

// Homepager finds the web page of packages, installed or not, by name: the
// source repository when the manager knows it, else the project's own site.
type Homepager interface {
	Homepages(names []string) map[string]string
}

// FillHomepages sets Homepage where it is still empty. With localOnly it asks
// only managers that answer from files on this computer, fast enough for a
// whole page of search results.
func FillHomepages(mgrs []Manager, pkgs []*model.Package, localOnly bool) {
	missing := map[model.Source][]*model.Package{}
	for _, p := range pkgs {
		if p.Homepage == "" {
			missing[p.Source] = append(missing[p.Source], p)
		}
	}
	var wg sync.WaitGroup
	for _, m := range mgrs {
		h, ok := m.(Homepager)
		want := missing[m.Name()]
		if !ok || len(want) == 0 || !m.Available() || localOnly && !answersLocally(m.Name()) {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			names := make([]string, len(want))
			for i, p := range want {
				names[i] = p.Name
			}
			pages := h.Homepages(names)
			for _, p := range want {
				p.Homepage = pages[p.Name]
			}
		}()
	}
	wg.Wait()
}

func answersLocally(src model.Source) bool {
	return src == model.SourcePacman || src == model.SourceApt || src == model.SourceXbps
}

var forges = []string{"github.com", "gitlab.com", "codeberg.org", "sr.ht"}

// projectPage picks the best of a package's links: a source repository if one
// is there, else the first web address.
func projectPage(links ...string) string {
	first := ""
	for _, link := range links {
		link = webURL(link)
		if link == "" {
			continue
		}
		for _, forge := range forges {
			if strings.Contains(link, "://"+forge+"/") {
				return link
			}
		}
		if first == "" {
			first = link
		}
	}
	return first
}

// webURL turns the address forms registries keep (git+https, git://, a user
// before the host, .git) into one a browser opens, or "".
func webURL(link string) string {
	link = strings.TrimPrefix(strings.TrimSpace(link), "git+")
	link = strings.Replace(link, "git://", "https://", 1)
	link = strings.Replace(link, "ssh://git@", "https://", 1)
	u, err := url.Parse(link)
	if err != nil || u.Host == "" || u.Scheme != "https" && u.Scheme != "http" {
		return ""
	}
	u.User = nil
	u.Path = strings.TrimSuffix(strings.TrimSuffix(u.Path, "/"), ".git")
	return u.String()
}

// parseFields reads "Name : x" / "URL : y" records, as pacman and apt print
// them, into a page per name.
func parseFields(out, nameKey, urlKey string) map[string]string {
	pages := map[string]string{}
	name := ""
	for _, line := range strings.Split(out, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok || strings.HasPrefix(line, " ") {
			continue
		}
		switch strings.TrimSpace(k) {
		case nameKey:
			name = strings.TrimSpace(v)
		case urlKey:
			if name != "" && pages[name] == "" {
				pages[name] = projectPage(v)
			}
		}
	}
	return pages
}

// localOutput runs a query in plain English. Unknown names only shorten the
// answer, so the exit code is ignored.
func localOutput(name string, args ...string) string {
	cmd := exec.Command(name, args...)
	cmd.Env = append(cmd.Environ(), "LC_ALL=C")
	out, _ := cmd.Output()
	return string(out)
}

func (p *Pacman) Homepages(names []string) map[string]string {
	return parseFields(localOutput("pacman", append([]string{"-Si", "--"}, names...)...), "Name", "URL")
}

func (a *Apt) Homepages(names []string) map[string]string {
	return parseFields(localOutput("apt-cache", append([]string{"show", "--no-all-versions", "--"}, names...)...), "Package", "Homepage")
}

func (d *Dnf) Homepages(names []string) map[string]string {
	pages := map[string]string{}
	args := append([]string{"repoquery", "--quiet", "--latest-limit=1", "--qf", `%{name} %{url}\n`}, names...)
	for _, line := range strings.Split(localOutput("dnf", args...), "\n") {
		if name, link, ok := strings.Cut(strings.TrimSpace(line), " "); ok {
			pages[name] = projectPage(link)
		}
	}
	return pages
}

func (x *Xbps) Homepages(names []string) map[string]string {
	return eachName(names, func(name string) string {
		return projectPage(localOutput("xbps-query", "-R", "-p", "homepage", name))
	})
}

func (b *Brew) Homepages(names []string) map[string]string {
	var body struct {
		Formulae []struct {
			Name     string `json:"name"`
			Homepage string `json:"homepage"`
			URLs     struct {
				Stable struct {
					URL string `json:"url"`
				} `json:"stable"`
				Head struct {
					URL string `json:"url"`
				} `json:"head"`
			} `json:"urls"`
		} `json:"formulae"`
	}
	out := localOutput("brew", append([]string{"info", "--json=v2", "--formula"}, names...)...)
	if json.Unmarshal([]byte(out), &body) != nil {
		return nil
	}
	pages := map[string]string{}
	for _, f := range body.Formulae {
		pages[f.Name] = projectPage(f.Homepage, f.URLs.Head.URL)
	}
	return pages
}

func (a *AUR) Homepages(names []string) map[string]string {
	query := url.Values{"arg[]": names}
	var body struct {
		Results []struct{ Name, URL string } `json:"results"`
	}
	if getJSON("https://aur.archlinux.org/rpc/v5/info?"+query.Encode(), &body) != nil {
		return nil
	}
	pages := map[string]string{}
	for _, r := range body.Results {
		pages[r.Name] = projectPage(r.URL)
	}
	return pages
}

func (c *Cargo) Homepages(names []string) map[string]string {
	return eachName(names, func(name string) string {
		var body struct {
			Crate struct{ Repository, Homepage string } `json:"crate"`
		}
		_ = getJSON("https://crates.io/api/v1/crates/"+url.PathEscape(name), &body)
		return projectPage(body.Crate.Repository, body.Crate.Homepage)
	})
}

// A Go tool's name is its import path.
func (g *Go) Homepages(names []string) map[string]string {
	return eachName(names, func(name string) string {
		parts := strings.Split(name, "/")
		if len(parts) < 3 || !strings.Contains(parts[0], ".") {
			return ""
		}
		return webURL("https://" + strings.Join(parts[:3], "/"))
	})
}

func (n *Npm) Homepages(names []string) map[string]string  { return npmPages(names) }
func (p *Pnpm) Homepages(names []string) map[string]string { return npmPages(names) }
func (b *Bun) Homepages(names []string) map[string]string  { return npmPages(names) }

func npmPages(names []string) map[string]string {
	return eachName(names, func(name string) string {
		var body struct {
			Homepage   string          `json:"homepage"`
			Repository json.RawMessage `json:"repository"`
		}
		_ = getJSON("https://registry.npmjs.org/"+strings.Replace(name, "/", "%2f", 1)+"/latest", &body)
		var repo struct{ URL string }
		if json.Unmarshal(body.Repository, &repo) != nil {
			_ = json.Unmarshal(body.Repository, &repo.URL)
		}
		return projectPage(repo.URL, body.Homepage)
	})
}

func (p *Pip) Homepages(names []string) map[string]string  { return pypiPages(names) }
func (p *Pipx) Homepages(names []string) map[string]string { return pypiPages(names) }
func (u *Uv) Homepages(names []string) map[string]string   { return pypiPages(names) }

func pypiPages(names []string) map[string]string {
	return eachName(names, func(name string) string {
		var body struct {
			Info struct {
				HomePage    string            `json:"home_page"`
				ProjectURLs map[string]string `json:"project_urls"`
			} `json:"info"`
		}
		_ = getJSON(uvBaseURL+"/pypi/"+url.PathEscape(name)+"/json", &body)
		var source, home string
		for label, link := range body.Info.ProjectURLs {
			switch strings.ToLower(label) {
			case "source", "source code", "repository", "code", "github":
				source = link
			case "homepage", "home":
				home = link
			}
		}
		return projectPage(source, home, body.Info.HomePage)
	})
}

// eachName looks names up one by one, a few at a time.
func eachName(names []string, page func(string) string) map[string]string {
	var mu sync.Mutex
	var wg sync.WaitGroup
	slots := make(chan struct{}, 8)
	pages := map[string]string{}
	for _, name := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			p := page(name)
			<-slots
			mu.Lock()
			pages[name] = p
			mu.Unlock()
		}()
	}
	wg.Wait()
	return pages
}

var homepageClient = &http.Client{Timeout: 5 * time.Second}

func getJSON(address string, into any) error {
	req, err := http.NewRequest(http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "gpk (https://github.com/neur0map/glazepkg)") // crates.io wants one
	resp, err := homepageClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(into)
}
