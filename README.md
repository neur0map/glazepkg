<div align="center">

# GlazePKG (`gpk`)

**One front end for the package managers you already use.**

Search, install, upgrade and roll back across **46 package managers**, plus the apps you installed by hand, with one set of commands or a full-screen view. `gpk` replaces none of them: it runs `pacman`, `brew`, `apt` or `npm` for you and shows the exact command first. One binary, no setup, macOS · Linux · Windows.

[![CI](https://img.shields.io/github/actions/workflow/status/neur0map/glazepkg/ci.yml?style=for-the-badge)](https://github.com/neur0map/glazepkg/actions/workflows/ci.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/neur0map/glazepkg?style=for-the-badge&color=00ADD8)](https://go.dev/)
[![Release](https://img.shields.io/github/v/release/neur0map/glazepkg?style=for-the-badge&color=4c1)](https://github.com/neur0map/glazepkg/releases)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue?style=for-the-badge)](LICENSE)
[![Downloads](https://img.shields.io/github/downloads/neur0map/glazepkg/total?style=for-the-badge&color=orange)](https://github.com/neur0map/glazepkg/releases)
[![Stars](https://img.shields.io/github/stars/neur0map/glazepkg?style=for-the-badge&color=yellow)](https://github.com/neur0map/glazepkg/stargazers)

![Browse everything installed, filter it, open a package, try a theme](demo/browse.gif)

</div>

---

## One syntax, every manager

You already juggle `brew`, `pip`, `cargo`, `npm`, `apt`, `pacman`, the AUR, each with its own flags, its own search, its own "what's even installed?". Move to a new machine and you relearn all of it.

`gpk` gives you one. If you know yay, you know gpk: the same short flags, for all 46.

```bash
gpk ffmpeg          # search every manager, pick a source, install
gpk -S ripgrep      # install (gpk finds whether it's in pacman, brew, cargo…)
gpk -Syu            # update everything, everywhere, in one go
gpk -R nodejs       # remove
```

### Find and install

> *One search. Every place it could be.*

Name something and gpk asks all your managers at once. What your system ships comes first, look-alike names from npm or PyPI after it, each with its version and description. Pick a number, read the command, go. A typo gets a suggestion.

![Search for bottom in every manager and install it from pacman](demo/install.gif)

### Keep it all current

> *Two managers, two commands, one yes.*

`gpk outdated` lists what is behind, wherever it came from. `gpk upgrade` takes a few names or everything, and shows the plan before it runs. `gpk hold` keeps a package where it is.

![List the updates and upgrade ruff from uv and prettier from npm together](demo/upgrade.gif)

### Take it back

> *Removed the wrong thing? Say undo.*

gpk remembers what it did, from the commands and from the full-screen view. `gpk history` shows it, `gpk undo` reverses the last step.

![Remove htop, look at the history and bring it back](demo/undo.gif)

### Clean up in one pass

> *Mark, mark, done.*

Bare `gpk` opens the full-screen view. Press `m` to mark packages from any manager, then `u` to upgrade or `x` to remove them together. Keys or mouse, whichever is closer.

![Mark two packages in the full-screen view and remove them together](demo/mark.gif)

## What you get

| | |
|---|---|
| **Flags you know** | pacman/yay short flags (`-S -Ss -Si -Syu -R -Q`) and plain words, across every manager |
| **Find it anywhere** | one search across all managers in parallel — versions, descriptions, "did you mean" on typos |
| **Eye candy** | themed `::`/`✓`/`✗` runs and a true-color TUI worth screenshotting |
| **Versions, handled** | pin `pkg@1.2.3`, pick interactively, `downgrade` to roll back, compared across formats |
| **AUR without a helper** | searches the AUR and builds with `makepkg` — showing you the PKGBUILD first |
| **Stay in control** | `hold` packages, `history` + `undo`, `autoremove` orphans, `clean` caches |
| **Backup & migrate** | `export` your whole setup to JSON, `import` it on the next machine |
| **The dashboard** | run bare `gpk` for a searchable, snapshotable, diffable TUI |
| **Scriptable** | `--json` everywhere + stable exit codes — drop it behind a GUI or CI |
| **Instant** | scans once, caches for 10 days, opens in milliseconds |

## Install

### Homebrew (macOS / Linux)

```bash
brew install gpk
```

### Arch Linux (AUR)

```bash
yay -S gpk-bin
```

### Nix (any Linux, macOS)

```bash
nix run github:neur0map/glazepkg          # try it without installing
nix profile install github:neur0map/glazepkg
```

### Go

```bash
go install github.com/neur0map/glazepkg/cmd/gpk@latest
```

### Pre-built binaries

Grab a binary from [releases](https://github.com/neur0map/glazepkg/releases) for macOS (ARM/Intel), Linux (x64/ARM), or Windows (x64/ARM).

### Keeping it up to date

`gpk update` replaces the binary in place, and is meant for the pre-built
downloads above. If a package manager installed gpk, that manager owns the file
and gpk will point you at it instead of fighting it:

| Installed with | Upgrade with |
|---|---|
| Homebrew | `brew upgrade gpk` |
| AUR | `yay -S gpk-bin` |
| Nix | `nix profile upgrade gpk` |
| Scoop / Chocolatey | `scoop update gpk` / `choco upgrade gpk` |
| a release download, `go install` | `gpk update` |

<details>
<summary><strong>Windows: seeing a "virus detected" or "Windows protected your PC" warning?</strong></summary>

It's a false alarm. The Windows build isn't signed yet, and antivirus tools often flag fresh, unsigned programs made with Go — the exact same code on macOS and Linux is fine. There's nothing harmful in it ([why this happens](https://go.dev/doc/faq#virus)).

Ways around it:

- **Skip the download and warning entirely** — install with Go:

  ```
  go install github.com/neur0map/glazepkg/cmd/gpk@latest
  ```

- **Confirm the file is the real one.** Every release ships a `checksums.txt`. In PowerShell:

  ```
  Get-FileHash .\gpk-windows-amd64.exe -Algorithm SHA256
  ```

  Check the result matches the line for that file in `checksums.txt`.

- **Let it run.** After checking the file: right-click it → Properties → tick **Unblock** → OK (or run `Unblock-File .\gpk-windows-amd64.exe`). If you get a blue "Windows protected your PC" box, click **More info → Run anyway**.

- **On a work computer?** You might not see a "Run anyway" button — that's your IT department blocking unsigned apps, and we can't change that from our side. Ask them to allow it, or use the Go install above.

</details>

<details>
<summary>Build from source</summary>

```bash
git clone https://github.com/neur0map/glazepkg.git
cd glazepkg && go build ./cmd/gpk
```

If `gpk` is not found after installing via `go install`, add Go's bin directory to your PATH:

```bash
export PATH="$PATH:$HOME/go/bin"
```

</details>

## Quick Start

```
gpk              Launch TUI
gpk update       Self-update to latest release
gpk version      Show current version
gpk --help       Show keybind reference
```

Just run `gpk`: move with the arrows or `j`/`k`, switch managers with `Tab`, search with `/`, install something new with `i`, press `s` to snapshot, `d` to see what changed since. The keys are listed at the bottom, and `?` explains them all.

The mouse works too: scroll with the wheel, click a tab, a row or a key hint, and click a row again to open it.

## Command line

gpk isn't only the dashboard. Every action has a typed command, and the
pacman/yay short flags work too, so you can drive it from the shell without
opening the TUI.

```
gpk firefox               # search and pick something to install (like yay)
gpk -S ffmpeg             # install
gpk -S ffmpeg --aur       # install, scoped to one manager
gpk install black@24.1.0  # install a specific version (or --pick-version to choose)
gpk versions black        # list installable versions, newest first
gpk -Ss ripgrep           # search every manager at once
gpk -Syu                  # update everything
gpk -R foo                # remove  (-Rns to take orphaned deps too)
gpk downgrade foo         # roll back to an earlier version
gpk -Sc                   # clear cached downloads
gpk autoremove            # remove dependencies nothing needs
gpk hold linux            # pin a package so upgrades skip it
gpk undo                  # reverse the last thing gpk did
gpk managers              # which managers are detected, with package counts
gpk apps                  # launchable desktop apps, the package behind each, and its size
gpk theme dracula         # switch the color theme (shared with the TUI)
gpk export -o pkgs.json   # back up everything installed
gpk import pkgs.json      # restore it on another machine (skips installed)
gpk -Qi foo               # info    ·  gpk -Q lists everything installed
gpk why openssl           # what depends on it (is it safe to remove?)
gpk snapshot              # record what's installed right now
gpk snapshot diff 2 1     # what changed between two snapshots (or `diff` vs live)
gpk -Qu --notify          # check for updates and raise a desktop notification
```

When a package exists in more than one manager, gpk lists them with versions and
lets you choose. Mistype a name and it suggests the closest match. Scope any
command with `--aur`, `--brew`, `-m pacman,aur`, or leave it off and let gpk
find it — or set a standing preference in the config so it never has to ask:

```toml
# ~/.config/glazepkg/config.toml
[install]
prefer = ["aur", "brew"]

[search]
bottom_up = true   # best match printed last, right above your prompt

[managers]
skip = ["pnpm"]    # leave these alone; see "One manager keeps failing" below

[appearance]
mouse = false      # give clicks back to the terminal, to select text without Shift
```

Miss yay's bottom-up search order? Pass `--bottomup` to `search` (or `-Ss`),
or set `bottom_up = true` as above to make it the default — `--topdown` flips
any single run back. Result numbers don't move: `1` is always the best match,
so the interactive `--install` picker means the same thing in either order.

### One manager keeps failing

A manager whose CLI is misconfigured fails on every run, which makes
`gpk upgrade` exit non-zero forever even when everything else worked. Take it
out of the rotation:

```bash
gpk managers skip pnpm      # or: gpk managers unskip pnpm
```

Skipped managers are left out of every command, still listed by `gpk managers`
so nothing disappears quietly, and still reachable when you name one directly
with `--manager pnpm`. The failure summary prints the exact command, so you
never have to look it up.

| Plain words | Short flags |
|---|---|
| `gpk install foo` | `gpk -S foo` |
| `gpk remove foo` | `gpk -R foo` |
| `gpk upgrade` | `gpk -Syu` |
| `gpk search foo` | `gpk -Ss foo` |
| `gpk list` | `gpk -Q` |

Output is colored to match your theme on a terminal and falls back to plain text
when piped. Run `gpk --help` for the full command and flag reference.

### Shell completion

Tab-completes subcommands, manager names, and your installed packages (for
`remove`, `upgrade`, `info`, `downgrade`, `hold`).

```bash
gpk completion bash > /etc/bash_completion.d/gpk      # bash
gpk completion zsh  > ~/.zfunc/_gpk                    # zsh (ensure ~/.zfunc is on $fpath)
gpk completion fish > ~/.config/fish/completions/gpk.fish
```

### Scripting & backends

Every read command takes `--json` (a stable `{gpk_version, schema, data}`
envelope), and `install`/`remove`/`upgrade`/`downgrade` accept `--json` to print
the resolved plan — manager, version, and the exact command — without running
anything. Exit codes are stable (`0` ok, `1` error, `2` "no", `3` ambiguous), so
gpk drops cleanly behind a GUI or script.

`gpk list --json` carries each package's installed size (`size_bytes`, plus a
human `size`) for pacman, aur, flatpak, dnf and xbps, read in one batched query
per manager and cached with the scan.

`gpk search --json` and `gpk info --json` add a package's `homepage` where it is
known, its source repository first, so a front end can show a README or a picture.
A search also lists managers that gave no answer in `unreachable`, next to `data`.

`gpk apps --json` lists what an app launcher shows: one row per launchable
desktop entry (yours, the system's and flatpak exports), joined to the package
that installed it:

```json
{"desktop_id":"firefox","name":"Firefox","generic_name":"Web Browser","icon":"firefox",
 "categories":["Network","WebBrowser"],"exec":"/usr/lib/firefox/firefox %u",
 "no_display":false,"terminal":false,"desktop_file":"/usr/share/applications/firefox.desktop",
 "package":"firefox","source":"pacman","version":"158.0.1-1","size":"302.0 MiB",
 "size_bytes":316628008,"location":"system"}
```

`source` is the owning manager (pacman, aur, dnf, xbps, apt, flatpak, snap) or
`local` for an entry no package owns, sized the way `gpk list -m local` measures
it. `package` is what to pass to `gpk remove -m <source>`; a local row without
one can't be removed by gpk. Several entries can share one package. The list is
cached and rescanned when an applications directory or a package database
changes; `--no-cache` forces a scan and `-m flatpak,local` narrows it.

`gpk list` shows what was installed on purpose, but with a named manager
`gpk remove` and `gpk installed` also find packages that came in as a
dependency (pacman, aur, dnf, xbps). Remove plans carry `required_by` when
other installed packages need the package; gpk never forces such a removal.

For a GUI driving installs, `install`, `remove` and `upgrade` take `--events`
(with `--yes`) and print one JSON object per line instead of the terminal
output:

```
{"event":"plan","action":"install","steps":[{"manager":"pacman","name":"ripgrep","version":"15.2.0-1"}]}
{"event":"step","index":0,"phase":"start"}
{"event":"log","index":0,"line":"(1/1) installing ripgrep"}
{"event":"progress","index":0,"done":1,"total":1}
{"event":"step","index":0,"phase":"done","exit":0}
{"event":"done","ok":true,"exit":0,"error":""}
```

`log` carries the manager's stdout and stderr line by line; `progress` appears
when its output has counts gpk can read (pacman, yay, paru, dnf, flatpak). The
stream always ends with one `done` event, also when gpk fails before planning
(`error` then holds the reason). SIGINT or SIGTERM is passed to the running
manager and the run ends with `"ok":false` and exit 130; exit codes are
otherwise the same as without `--events`. Nothing can be asked on the stream,
so `--events` refuses `--json` and `--pick-version` (pin with `name@version`).

Commands that need root run through `sudo` by default. `--privilege` (or the
`GPK_PRIVILEGE` environment variable) picks another way: `pkexec` for a
desktop session without a terminal, `none` when the caller is root already, or
`auto` for sudo on a terminal and pkexec otherwise. Under pkexec, yay and paru
escalate with `--sudo pkexec`; building from the AUR with plain makepkg needs a
terminal and gpk says so instead of starting it.

### Snapshots on a schedule

`gpk snapshot` writes to the same store the TUI's `s` uses, so a systemd timer,
launchd agent or cron entry can take periodic snapshots and you can diff any two
of them later to find what changed inside a time window.

```bash
gpk snapshot --keep 30          # take one, keep only the newest 30
gpk snapshot list               # newest first, numbered
gpk snapshot diff 5 2           # compare two saved snapshots
gpk snapshot diff 5             # compare one against the system right now
gpk snapshot diff --json        # newest snapshot vs live, as JSON
```

Pair it with `gpk outdated --notify` to get a desktop notification when updates
land — `osascript` on macOS, `notify-send` on Linux, a toast on Windows. gpk
still runs and exits; nothing stays resident.

<details>
<summary><strong>Keybindings</strong></summary>

| Key | Action |
|-----|--------|
| `j`/`k`, `↑`/`↓` | Navigate |
| `g` / `G` | Jump to top / bottom |
| `Ctrl+d` / `Ctrl+u` | Half-page down / up |
| `PgDn` / `PgUp` | Page down / up |
| `Tab` / `Shift+Tab` | Cycle manager tabs |
| `f` | Cycle the size and updates filter |
| `/` | Fuzzy search |
| `Enter` | Package details |
| `u` | Upgrade the package |
| `x` | Remove the package |
| `d` (detail) | View dependencies |
| `Enter` (deps screen) | Open the selected dependency's details |
| `h` (detail) | Package help/usage |
| `m` (detail) | Open man page |
| `o` (detail) | Open package page in browser |
| `e` (detail) | Edit description |
| `i` | Search + install packages |
| `m` | Mark several packages, `Esc` to stop |
| `Space` (marking) | Mark the package |
| `s` | Save snapshot |
| `d` | Diff against last snapshot |
| `e` | Export (JSON or text) |
| `r` | Force rescan |
| `U` | System update for the active manager tab |
| `Q` | View / cancel the operation queue |
| `?` | Help overlay |
| `q` | Quit |

</details>

<details>
<summary><strong>Package Operations</strong></summary>

### Upgrade (`u`)

Press `u` on a package, in the list or on its page. A window shows the exact command. When sudo needs your password (apt, pacman, dnf, snap, apk, xbps) it has a field for it; `Enter` confirms. The upgrade runs in the background while you keep using the TUI.

### Remove (`x`)

Press `x` on a package. Managers that support it (apt, pacman, dnf, xbps) offer two ways, chosen with the up and down keys: the package only, or with the dependencies nothing else needs. If the package is required by other packages, a warning is shown before proceeding.

### Search + Install (`i`)

Press `i` from the package list to open the search view. Type a query and results stream in from all installed managers in parallel. Results are grouped by name, your system's manager first; `Enter` on a row shows the other managers that have it. Press `i` on a result to install it. Already-installed packages are marked.

### Multi-Select (`m`)

Press `m` to start marking and `Space` to mark. Move, search and change tabs as usual; the marks stay. Press `u` to upgrade or `x` to remove all of them. The window lists what needs sudo and what doesn't, and asks for your password once.

All operations work on macOS, Linux, and Windows. Each manager maps to its correct native command automatically.

</details>

<details>
<summary><strong>Supported Package Managers (46)</strong></summary>

| Manager | Platform | What it scans | Descriptions |
|---------|----------|---------------|-------------|
| **brew** | macOS/Linux | Installed formulae and casks | batch via JSON |
| **pacman** | Arch | Explicit native packages | `pacman -Qi` |
| **AUR** | Arch | Foreign/AUR packages | `pacman -Qi` |
| **apt** | Debian/Ubuntu | Installed packages | `apt-cache show` |
| **dnf** | Fedora/RHEL | Installed packages | `dnf info` |
| **snap** | Ubuntu/Linux | Snap packages | `snap info` |
| **pip** | Cross-platform | Top-level Python packages | `pip show` |
| **pipx** | Cross-platform | Isolated Python CLI tools | — |
| **cargo** | Cross-platform | Installed Rust binaries | — |
| **go** | Cross-platform | Go binaries in `~/go/bin` | — |
| **npm** | Cross-platform | Global Node.js packages | `npm info` |
| **pnpm** | Cross-platform | Global pnpm packages | `pnpm info` |
| **bun** | Cross-platform | Global Bun packages | — |
| **flatpak** | Linux | Flatpak applications | `flatpak info` |
| **MacPorts** | macOS | Installed ports | `port info` |
| **pkgsrc** | NetBSD/cross-platform | Installed packages | `pkg_info` |
| **opam** | Cross-platform | OCaml packages | `opam show` |
| **gem** | Cross-platform | Ruby gems | `gem info` |
| **pkg** | FreeBSD | Installed packages | inline from scan |
| **composer** | Cross-platform | Global PHP packages | inline from JSON |
| **mas** | macOS | Mac App Store apps | — |
| **apk** | Alpine Linux | Installed packages | `apk info` |
| **nix** | NixOS/cross-platform | Nix profile, nix-env, and NixOS system packages | `nix-env -qa` |
| **conda/mamba** | Cross-platform | Conda environments | — |
| **luarocks** | Cross-platform | Lua rocks | `luarocks show` |
| **XBPS** | Void Linux | Installed packages | `xbps-query` |
| **Portage** | Gentoo | Installed ebuilds via `qlist` | `emerge -s` |
| **Guix** | GNU Guix | Installed packages | `guix show` |
| **winget** | Windows | Windows Package Manager | — |
| **chocolatey** | Windows | Chocolatey packages (v1 + v2) | — |
| **scoop** | Windows | Scoop packages | — |
| **nuget** | Cross-platform | NuGet global package cache | — |
| **powershell** | Cross-platform | PowerShell modules | via scan |
| **maven** | Cross-platform | Local Maven artifacts in `~/.m2/repository` | — |
| **windows-updates** | Windows | Pending Windows system updates | — |
| **am** | Linux | AppImage apps via AM/AppMan | inline from scan |
| **gvm** | Cross-platform | Go toolchains installed via gvm | — |
| **mise** | Cross-platform | Tools managed by mise | — |
| **quicklisp** | Cross-platform | Common Lisp libraries via Quicklisp | — |
| **softwareupdate** | macOS | Pending macOS system updates | inline from scan |
| **local** | Linux | Apps installed outside any package manager — desktop entries (Zed, Discord, Termius…) and standalone binaries (Claude Code, omp…) | from `.desktop` / path |
| **aqua** | Cross-platform | CLI tools declared in `aqua.yaml` and the global aqua config | — |
| **bin** | Cross-platform | Pre-compiled binaries installed by `bin` from GitHub/GitLab/http | — |
| **dotnet-tool** | Cross-platform | .NET global tools (`dotnet tool install -g`) | — |

- Managers that aren't installed are silently skipped — no errors, no config needed.
- Descriptions are fetched in the background and cached for 24 hours.
- Packages with available updates show a `↑` indicator next to their version (checked every 7 days).
- Press `d` in the detail view to see full dependency tree for any package.
- Press `h` in the detail view to see the package's `--help` output.
- Press `e` in the detail view to add custom descriptions — these persist across sessions and won't be overwritten.

</details>

<details>
<summary><strong>Snapshots & Diffs</strong></summary>

GlazePKG can track how your system changes over time:

1. **Snapshot** (`s`) — saves every package name, version, and source to a timestamped JSON file
2. **Diff** (`d`) — compares your current packages against the last snapshot, showing:
   - **Added** packages (new installs)
   - **Removed** packages (uninstalls)
   - **Upgraded** packages (version changes)

Use this to audit what changed after a `brew upgrade`, track drift across machines, or catch unexpected installs.

</details>

<details>
<summary><strong>Data Storage</strong></summary>

All data lives under `~/.local/share/glazepkg/` (respects `XDG_DATA_HOME`):

| Data | Path | Retention |
|------|------|-----------|
| Scan cache | `cache/scan.json` | 10 days (auto-refresh) |
| App list cache | `cache/apps.json` | 24 hours, or until an app or package changes |
| Description cache | `cache/descriptions.json` | 24 hours |
| Update cache | `cache/updates.json` | 7 days |
| User notes | `notes.json` | Permanent |
| Snapshots | `snapshots/*.json` | Permanent |
| Exports | `exports/*.json` or `*.txt` | Permanent |

</details>

## Contributing

Want to add a package manager or fix a bug? Check out [CONTRIBUTING.md](CONTRIBUTING.md). Each manager is a single Go file — easy to add.

## Built With

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) — terminal styling
- [Bubbles](https://github.com/charmbracelet/bubbles) — TUI components
- [Fuzzy](https://github.com/sahilm/fuzzy) — fuzzy matching

## Star History

<a href="https://star-history.dera.page/#neur0map/glazepkg&type=date&legend=top-left">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://star-history.dera.page/svg?repos=neur0map/glazepkg&type=date&theme=dark&legend=top-left" />
   <source media="(prefers-color-scheme: light)" srcset="https://star-history.dera.page/svg?repos=neur0map/glazepkg&type=date&legend=top-left" />
   <img alt="Star History Chart" src="https://star-history.dera.page/svg?repos=neur0map/glazepkg&type=date&legend=top-left" />
 </picture>
</a>

## License

[GPL-3.0](LICENSE)
