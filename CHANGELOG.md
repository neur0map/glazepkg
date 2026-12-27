# Changelog

Notable changes to gpk. Dates are roughly when work landed; the format loosely
follows Keep a Changelog.

## Unreleased

### Added
- The TUI takes the mouse: the wheel scrolls, a click chooses a tab, a row, a
  Yes/No button or any key hint at the bottom, and a second click opens what is
  chosen. A click outside a window closes it. To select text while gpk runs,
  hold Shift (Option on macOS), or set `mouse = false` under `[appearance]`
  (#71).
- `gpk info` shows a package's home page, its source repository when known.
  `search --json` and `info --json` carry it as `homepage`, and a search names
  managers that gave no answer in `unreachable`.

### Changed
- gpk calls itself what it is: one front end for the package managers you already
  use. The README shows each main feature with its own short recording (#70).
- The TUI uses the whole height of the terminal, sizes the name and version
  columns to what they hold, and shows every key hint, on as many lines as they
  need, most useful first. A message no longer covers the hints.
- `u` and `x` act on the chosen package from the list, not only from its page.
- The password is typed once and Enter confirms. gpk asks for it only when sudo
  would, and typing it no longer moves the choices in the remove window. When
  no password is needed a removal starts on No; `y` and `n` answer directly.
- Marking (`m`) shows a marker on every row, and Esc ends it. Arrow keys move
  the list while the search box is open. One Esc leaves the install search.
- The theme window previews on the real screen, the diff scrolls, and the size
  filter leaves out packages of unknown size and says how many.
- The install search names managers that gave no answer, and shows which rows
  under a name are already installed. The `p` key, which did nothing, is gone.

### Fixed
- `yay -S gpk-bin` failed its checksum when an older download was still in the
  folder. The download now has the version in its name (#80).
- Removing a hand-installed app no longer deletes a folder it shares with others,
  such as `~/.local/opt`, npm's global `node_modules` or uv's Pythons. A folder
  goes only when it carries the app's name.
- Packages added with `nix profile` are listed even when Nix keeps its new CLI
  behind a flag, and remove and upgrade work on them. `nix-env` refused to.
- A pacman or brew search that finds nothing is no longer called a failure.
- Borders and columns stay in line when a description is not plain English:
  long text was cut in the middle of a character. Tabs wrap between tabs, and
  rows fit on terminals narrower than 74 columns (#70).
- dnf5 (Fedora 41 and later): installed packages, search, and removal with
  unused dependencies work again. A plain `gpk remove` now keeps dependencies
  under dnf, as `--with-deps` promises.
- A search marks a package as installed only under the manager that has it, not
  under every manager with a package of that name.
- A search or install that finds nothing says so, instead of blaming the
  connection to pacman.
- Search lists an exact name first, then the system's managers before the
  language registries, whose look-alike names used to come between them. In the
  TUI, installing a name that several managers have picks the system's one, as
  `gpk install` does.
- `gpk history` holds `gpk -Syu` and what was done in the TUI, so `gpk undo` no
  longer reverses an older command in their place.
- The `local` manager leaves the programs of uv and pipx tools to uv and pipx;
  `ruff` was listed twice, and removing the second one broke the first.
- AUR installs and upgrades started in the TUI run in the terminal, so the sudo
  prompt from yay, paru or makepkg is visible and can be answered. A failed run
  stays on screen until Enter (#76).
- winget: installed packages, updates and search results are read from the
  tables current winget prints, with one unbroken separator line, in any
  language, and with shortened names (#75).
- winget: packages show the source they came from, and a scan starts winget
  once instead of twice (#78).
- `gpk outdated` checks Maven artifacts in parallel against
  `maven-metadata.xml`, instead of one slow search request each (#77).

## v0.7.0 (2026-11-16)

### Added
- `gpk list --json` fills `size_bytes` and `size` with the installed size for
  pacman, aur, flatpak, dnf and xbps. Each manager answers in one batched query
  (`expac` when installed, otherwise `pacman -Qi`; `flatpak list` with the size
  column; `rpm -qa`; `xbps-query -p installed_size`), so a scan costs one extra
  command per manager, and the sizes are cached with the scan. The scan cache
  carries a version now, so the first run after upgrading rescans once instead
  of serving a cache without sizes for up to ten days.
- `gpk apps [--json] [--no-cache] [-m managers] [filter]` lists every launchable
  desktop entry (the user's, the system's in `$XDG_DATA_DIRS`, and flatpak
  exports) with its name, icon, categories and Exec line, joined to the package
  that owns it (pacman, aur, dnf, xbps, apt, flatpak or snap) with that
  package's version and installed size. Entries no package owns report
  `source: "local"` and the size the local manager measures, with a `package`
  name when `gpk remove -m local` can remove them. A user copy of a packaged
  entry still belongs to the package. Ownership is one batched query; the list
  is cached and rescanned when an applications dir or a package database
  changes, or after 24 hours.
- `--events` on `install`, `remove` and `upgrade` (with `--yes`) prints NDJSON
  on stdout for GUIs: a `plan` event, then per step `start`, the manager's
  output as `log` lines (stdout and stderr), `progress` counts read from
  pacman, yay, paru, dnf and flatpak output, and `done` with the exit code,
  closing with one final `done` event that also covers failures before the
  plan. SIGINT and SIGTERM are passed to the running manager and end the run
  with `"ok":false` and exit 130. Other exit codes are unchanged. Nothing can
  be asked on an event stream, so `--events` needs `--yes` and refuses
  `--json` and `--pick-version`.
- `--privilege sudo|pkexec|none|auto` (or `GPK_PRIVILEGE`) chooses how commands
  that need root are run: sudo as before, pkexec for a desktop session without
  a terminal, `none` for callers that are root already, or `auto` (sudo with a
  terminal, pkexec without one when it is installed). JSON plans show the
  command as it will run. Under pkexec, yay and paru get `--sudo pkexec`; an
  AUR build with plain makepkg stops with an error asking for a terminal,
  since makepkg prompts for the sudo password itself. The flag works with the
  pacman-style operations too (`gpk -Sy --privilege pkexec` still refreshes).
- Flatpak search results carry the app id as `id` in `--json`, and installing
  a flatpak by app id or by its display name now installs the app id.
- `gpk remove` and `gpk installed` with a named manager (`-m pacman`, `aur`,
  `dnf` or `xbps`) also find packages installed as dependencies, which the
  scan leaves out (`pacman -Qi`, `rpm -q`, `xbps-query`); `gpk list` still
  shows only what was installed on purpose. Remove plans (`--json` and the
  `--events` plan) carry `required_by` for a package other installed packages
  need, so a GUI can warn first: pacman's Required By, every package requiring
  anything an rpm provides (its sonames and pkgconfig names, not only its
  name), or `xbps-query -X`. gpk never forces such a removal; the manager
  refuses it and says why.

## v0.6.7 — 2026-08-16

### Fixed
- `gpk update` no longer overwrites a binary a package manager owns. Installing
  gpk with Homebrew, the AUR, Nix, Scoop or Chocolatey and then running
  `gpk update` used to replace the managed file, which desyncs that manager's
  database: brew reverts it on the next upgrade, pacman flags it as modified,
  and the Nix store is read-only so it just failed. gpk now asks who owns the
  running binary and names the right command instead. The TUI's update banner
  says the same thing rather than always suggesting `gpk update`.
  Self-update is untouched for release downloads and `go install`.

### Added
- A `noselfupdate` build tag that compiles the self-updater out entirely, for
  distributions that manage gpk themselves. The Nix package builds with it, and
  it is what a homebrew-core formula needs: core's policy requires self-update
  to be disabled. `packaging/homebrew/gpk.rb` is the core candidate that builds
  from source; the tap formula and its pre-built binaries are unchanged.

## v0.6.6 — 2026-08-16

### Added
- `gpk managers skip <name>` (and `unskip`) takes a manager out of the rotation
  by writing `[managers] skip` in the config. A manager whose CLI is
  misconfigured fails on every single run, which made `gpk upgrade` exit
  non-zero forever even when every other manager succeeded, and the only way
  out was naming every other manager by hand. Skipped managers drop out of
  scans, lists and upgrades in both the CLI and the TUI, still appear in
  `gpk managers` marked as skipped so nothing vanishes quietly, and are still
  reachable with `--manager <name>`. The failure summary prints the command.

### Fixed
- `dotnet-tool` no longer reports itself available with no .NET SDK installed.
  A machine carrying just the host and runtime fails every `dotnet tool`
  command, so gpk was adding a guaranteed failure to every `gpk upgrade` there.
- `aqua` no longer reports itself available with no config for it to act on.
  Without one, aqua's own commands exit with "configuration file isn't found".
- The cli tests pin their config and data dirs, so a developer's own
  `config.toml` can no longer decide whether the suite passes.

## v0.6.4 — 2026-08-16

### Fixed
- `local` scans no longer ask the system package database once per file. Every
  executable in a bin dir and every `.desktop` entry in a system dir used to
  cost its own `dpkg -S` (or `pacman -Qo`) subprocess, and dpkg walks its whole
  file list on each call, so a populated `/usr/local/bin` made `gpk list` crawl
  on Debian and Ubuntu. Both tools accept many paths at once, so it is one
  query now: 136ms for 300 paths against a projected 30s one at a time.
- The integration suite stopped scanning the machine six times. Each CLI test
  had its own data dir and bypassed the cache, so all six did a full live scan;
  the Linux job was using 117 of its 120 allowed seconds and had already failed
  once. It shares one scan now and takes a third of the time.

## v0.6.3 — 2026-08-16

### Added
- `gpk snapshot` — the snapshot store the TUI writes with `s`, exposed as a
  subcommand so a systemd timer or launchd agent can take periodic snapshots
  (#64). `snapshot list` numbers them newest-first, `snapshot diff A B` compares
  any two (a list index, a path, `latest`, or `live` for the system right now),
  and `snapshot prune --keep N` / `snapshot --keep N` stops scheduled snapshots
  growing without bound. `--json` throughout.
- `gpk outdated --notify` raises a desktop notification when updates exist,
  using what the OS already ships — `osascript` on macOS, `notify-send` on
  Linux, a toast on Windows (#29). gpk still runs and exits; no daemon, no menu
  bar, no cgo. Schedule it yourself.
- `aqua` source — CLI tools declared in `aqua.yaml` and the global aqua config
  (#66). Lists, searches the registries, and adds tools to the global config;
  bulk upgrade targets that config explicitly.
- `bin` source — pre-compiled binaries installed by
  [bin](https://github.com/marcosnils/bin) from GitHub/GitLab/http (#67). Reads
  bin's own config, detects updates via `bin update --dry-run`, and supports
  install/upgrade/remove.
- `dotnet-tool` source — .NET global tools from `dotnet tool install -g` (#65),
  with search and update detection through nuget.org. `--dotnet` works as a
  manager selector.
- Long-running steps report progress. A package manager that prints nothing for
  a while now gets a "still running" line at widening intervals naming the
  manager, the command and the elapsed time, instead of leaving the terminal
  looking dead; `gpk` also shows a spinner while it does its own scanning and
  update checks.
- `gpk search --bottomup` (alias `--reverse`) prints results in reverse order
  so the best match lands at the bottom, right above the prompt, like
  `yay --bottomup`. Result numbers don't move — 1 is always the best match —
  so the interactive `--install` picker selects the same packages in either
  order. Set `[search] bottom_up = true` in the config to make it the default;
  `--topdown` overrides it for a single run.
- `local` source (Linux) — detects and removes apps installed outside any
  package manager: GUI apps that drop an XDG `.desktop` entry (Zed, Discord,
  Termius…) and standalone CLI binaries dropped into `~/.local/bin` or
  `/usr/local/bin` by a `curl | sh` installer (Claude Code, omp…). Anything a
  system package manager owns, and any `#!` interpreter script (pip/pipx/npm
  entry points, shell wrappers), is deliberately skipped. Shows up as its own
  `local` tab in the TUI and under `gpk -m local`; `gpk -R <app>` removes the
  app's files — desktop entry, launcher, and self-contained install dir —
  leaving user config/data untouched.

### Fixed
- `pip` is detected and driven as `pip3` when only `pip3` exists, which is the
  default on Homebrew Python and several distro packages (#68).
- A failed manager in a multi-manager run (`gpk -Syu`, `clean`, `autoremove`) is
  restated in a summary at the end, with its exit status, its command, how many
  managers did succeed, and how to retry or skip it. Previously the only notice
  scrolled past thousands of lines earlier and the run just exited 1.
- `gpk upgrade`/`install`/`remove`/`downgrade`/`undo` with nothing able to
  answer the confirmation prompt (a closed stdin, `</dev/null`, a timer unit)
  now fail with an actionable error instead of printing "cancelled" and exiting
  0 after doing nothing.
- Ctrl-C during a package-manager run goes to the manager rather than killing
  gpk first, so the transaction decides when to stop and gpk still reports the
  outcome. A second Ctrl-C abandons it and exits 130.

## v0.6.0 — 2026-06-21

### Added
- Installing an AUR package without a helper shows its PKGBUILD for review
  before `makepkg` builds it, so you see exactly what runs (yay/paru style).
- `gpk versions <pkg>` — lists a package's installable versions per manager,
  newest-first via the version comparator (`--json` too), so a backend can build
  its own picker without driving the interactive `--pick-version` prompt.
- `gpk why <pkg>` — lists the installed packages that depend on one, answering
  "what needs this, is it safe to remove" (`brew uses` / `pacman -Qi` Required
  By). Reverse deps are derived generically by inverting dependency lists.
- `gpk -S install <pkg>` / `-R remove <pkg>` tolerate the redundant verb after
  the flag, so mixing the two forms does the obvious thing.
- `gpk info` on an installed package now fills in its description and
  dependencies (fetched and cached on demand), reading like `pacman -Qi` /
  `brew info` instead of just name/version/source.
- When a name lives in several managers, the source picker (and the scripted
  "available in" message) now lists OS/system managers first, and pressing Enter
  installs the top one — so `gpk install ffmpeg` defaults to the system package,
  not a same-named library on PyPI/npm/crates.io.
- Manager preference: set `[install] prefer = ["aur", "brew"]` in the config and
  gpk resolves a package found in several managers to your top choice instead of
  asking.
- `gpk install <pkg> --pick-version` — choose the version interactively from a
  newest-first list, for managers that can install a specific version.
- `gpk export` / `gpk import` — back up the installed set to a file and restore
  it on another machine (cross-manager, brew-bundle style); import skips what's
  already present and previews the rest.
- `gpk theme [name]` — list the color themes with a live palette swatch, or set
  the active one; shared with the TUI via the config file.
- `gpk refresh` (and `-Sy`) rebuilds the scan cache from a fresh scan, gpk's
  take on syncing databases. A bare `-Sy` no longer errors.
- `--json` plan output on install/remove/upgrade/downgrade: prints the resolved
  steps (manager, name, version, exact command) without running anything, so a
  GUI or script can drive gpk as a backend.
- Shell completion: `gpk completion bash|zsh|fish` prints a script that
  tab-completes subcommands, manager names, and — from the scan cache —
  installed package names for remove/upgrade/info/downgrade/hold.
- Install plans preview the dependencies an install pulls in and the download /
  installed size (pacman), so you see exactly what's coming before confirming.
- `gpk managers` — a system overview of every supported manager: which are
  detected and how many packages each holds, drawn as a colored bar chart (and
  `--json`).
- Holds: `gpk hold <pkg>` pins a package so `gpk upgrade`/`-Syu` leave it alone
  (pacman gets a real `--ignore`); `gpk unhold` and `gpk holds` manage the list,
  and held packages drop out of `gpk outdated`.
- Action history and undo: every install/remove/upgrade/downgrade is logged;
  `gpk history` shows recent actions and `gpk undo` reverses the last one
  (install↔remove, and downgrade restores the prior version).

- pacman/yay short flags across the CLI: `-S`, `-Ss`, `-Si`, `-Syu`, `-Su`,
  `-Sc`/`-Scc`, `-R`, `-Rs`/`-Rns`, `-Q`, `-Qi`, `-Qs`, `-Qu`, `-Qdt`. They map
  onto the plain-word subcommands, so muscle memory from pacman/yay just works.
- `gpk search` — searches every installed manager in parallel, deduplicates by
  name, and shows the manager, version, description, and whether it's already
  installed. `--install`/`-i` turns the results into a numbered picker.
- `gpk <pkg>` with no subcommand searches and offers to install, the way
  `yay <pkg>` does.
- Smart install. When a name lives in several managers, gpk lists them with
  versions and lets you pick instead of bailing out; scripts still get exit 3.
  When a name isn't found anywhere, it suggests the closest matches.
- "Did you mean" for mistyped subcommands (`gpk instal` → `install`).
- Inline manager selectors: `--aur`, `--brew`, `--cask`, … as shorthand for
  `--manager <name>`, combinable with the existing `-m`.
- Version pinning on install: `gpk install black@24.1.0`, for the managers that
  support it (pip, pipx, uv, npm, pnpm, bun, go, gem, composer, conda, apt,
  cargo).
- `gpk upgrade` with no arguments (and `-Syu`) upgrades everything, running each
  manager's native bulk-upgrade command.
- `gpk downgrade <pkg>` — installs an earlier version, with a version picker
  populated from each manager (pacman reads its local cache and reinstalls via
  `pacman -U`; others list remote versions). Accepts `name@version` directly.
- `gpk clean` (`-Sc`/`-Scc`) clears cached downloads across managers.
- `gpk autoremove` (`-Qdt` to just list) removes orphaned dependencies.
- `gpk list <term>` filters the installed list by name or description.
- Themed, color-aware CLI output that follows the TUI palette, with plain text
  preserved for pipes, `NO_COLOR`, and non-terminals.
- Five more managers: AM/AppMan (AppImage), gvm, mise, Quicklisp, and macOS
  `softwareupdate` — bringing the total to 42.
- Every write command's run is themed end to end — a `::` progress line and a
  colored `✓`/`✗` per package (install/remove/upgrade/downgrade/clean/
  autoremove) — so a failed step reads clearly instead of trailing off after
  the tool's raw output.

### Changed
- The scan progress bar fills smoothly at 60fps (spring-animated) instead of
  jumping between per-manager completions.
- Downgrade lists cached versions newest-first with a cross-format version
  comparator (epochs, pacman pkgrel, apt revisions, pip post-releases, tilde
  pre-releases, leading-v tags), following Debian's ordering.

- An unknown first argument is now treated as a search query rather than a hard
  error, matching yay.
- CLI commands parse tool output under a C locale, so field names read the same
  on non-English systems; interactive prompts still appear in your language.
- `gpk outdated` ends with a hint pointing at `gpk upgrade`, so the list leads
  straight into the action.
- Install resolution searches managers concurrently, so `gpk install <name>`
  without `--manager` returns in a fraction of the time on multi-manager hits.

### Fixed
- pip/gem/luarocks install to the user (`pip install --user` outside a venv,
  `gem install --user-install`, `luarocks install --local`) so they work on a
  stock system without sudo and without tripping pip's PEP 668 guard.
- `gpk upgrade` (bulk) no longer silently upgrades a held package on managers
  whose bulk command can't exclude it — it skips that manager with a warning
  instead of upgrading what you held (only pacman could honor it before).
- A bareword close to a short subcommand (`gpk less`, `gpk yay`, `gpk helm`) is
  now installed, not rejected as a "did you mean" typo; suggestions stay for
  real near-misses like `gpk instal`.
- `gpk install -- -dashpkg` keeps the `--` separator so dash-prefixed package
  names parse instead of erroring as unknown flags.
- `why --json` / `versions --json` return exit 2 when not installed / no
  versions, matching their human-mode exit codes.
- AUR works without yay/paru installed: search queries the AUR RPC directly,
  and install/upgrade build from source with `makepkg` — so `gpk search`,
  `gpk install <pkg> --aur`, and bare `gpk <aur-pkg>` find and install packages
  like `gpk-bin` on any box with base-devel, no helper required.
- A transient network failure while querying a manager (e.g. the AUR RPC
  timing out) now reports "couldn't reach <manager>" with exit 1 across the
  read commands (`search`, `install`, `info`, `versions`), instead of the
  misleading "not found"/"no versions" (exit 2). The AUR search retries once.
- `install --manager <m>` works for managers that can install but not search
  (go, pipx, bun, …): an explicitly named manager is trusted instead of failing
  with "not found".
- `gpk export --json` is accepted (export always emits the envelope), so the
  advertised `--json` flag now works uniformly on every read command.
- `gpk` with no subcommand falls back to help when stdout isn't a terminal
  (pipes, scripts, CI) instead of failing with an opaque "could not open a new
  TTY" error.
- Self-update works on symlinked installs (Homebrew and similar), verifies the
  download against the release checksums, and reports "already up to date" as a
  success instead of an error.
- winget install/upgrade/remove match packages by their display name, fixing
  "no installed package found" for packages whose Id differs from their name.
- go upgrade resolves the module path (no more "malformed module path"), and go
  remove deletes the binary on Windows too.
- aur install/upgrade elevate with sudo when no AUR helper is installed.
- nuget is read-only: its global cache holds restored libraries, which can't be
  managed as `dotnet tool` entries.
- TUI: the U key updates every manager with a bulk upgrade; queued operations no
  longer leave a stale notification, a finished batch starts the next queued op,
  and a background removal no longer pulls you out of an unrelated detail view.
- State files (snapshots, notes, config) are written atomically, so an
  interrupted write can't truncate them into silent data loss.
