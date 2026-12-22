package cli

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

	"github.com/neur0map/glazepkg/internal/manager"
	"github.com/neur0map/glazepkg/internal/model"
	"github.com/neur0map/glazepkg/internal/snapshot"
)

func init() {
	subcommands["upgrade"] = runUpgrade
}

func runUpgrade(args []string, mgrs []manager.Manager, version string, stdout, stderr io.Writer, stdin io.Reader) (code int) {
	args = prepManagerArgs(args, mgrs)
	fs := flag.NewFlagSet("upgrade", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		mgrFlag     = fs.String("manager", "", "manager to upgrade from; required if a name is installed in multiple")
		yesFlag     = fs.Bool("yes", false, "skip the confirmation prompt")
		dryRunFlag  = fs.Bool("dry-run", false, "print the command(s) without executing")
		quietFlag   = fs.Bool("quiet", false, "suppress progress on stderr")
		noCacheFlag = fs.Bool("no-cache", false, "bypass the scan cache; do a fresh live scan")
		jsonFlag    = fs.Bool("json", false, "emit the resolved plan as JSON and exit (no execution)")
		eventsFlag  = fs.Bool("events", false, "stream NDJSON progress events on stdout (needs --yes)")
	)
	fs.BoolVar(yesFlag, "y", false, "alias for --yes")
	fs.BoolVar(quietFlag, "q", false, "alias for --quiet")
	fs.StringVar(mgrFlag, "m", "", "alias for --manager")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return ExitOK
		}
		return ExitErr
	}

	var ev *eventRun
	if *eventsFlag {
		ev, stderr = startEvents(stdout, stderr)
		defer func() { ev.finish(code) }()
		if c, ok := eventsFlagsOK(*yesFlag, *jsonFlag, stderr); !ok {
			return c
		}
		*quietFlag = true
	}

	filtered, err := parseManagerFilter(*mgrFlag, mgrs)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return ExitErr
	}

	st := newStyler()
	r := newPromptReader(stdin)

	names := fs.Args()
	if len(names) == 0 {
		return runUpgradeAll(ev, filtered, *yesFlag, *dryRunFlag, *quietFlag, *jsonFlag, version, st, r, stdout, stderr)
	}

	pkgs, err := collectPackages(filtered, *noCacheFlag, true, stderr, false)
	if err != nil {
		fmt.Fprintf(stderr, "error: scan failed: %v\n", err)
		return ExitErr
	}

	type plan struct {
		pkg model.Package
		mgr manager.Manager
	}
	var plans []plan
	holds := snapshot.LoadHolds()
	for _, name := range names {
		var matches []model.Package
		for _, p := range pkgs {
			if p.Name == name {
				matches = append(matches, p)
			}
		}
		if len(matches) == 0 {
			fmt.Fprintf(stderr, "error: %q is not installed in any searched manager\n", name)
			return ExitNegative
		}
		if len(matches) > 1 {
			srcs := make([]string, len(matches))
			for i, m := range matches {
				srcs[i] = string(m.Source)
			}
			fmt.Fprintf(stderr, "error: %q installed in %d managers (%s); use --manager to pick\n",
				name, len(matches), strings.Join(srcs, ", "))
			return ExitAmbiguous
		}
		if snapshot.IsHeld(holds, matches[0].Source, name) {
			if !*quietFlag {
				fmt.Fprintf(stderr, "%s is held; skipping (run `gpk unhold %s` to upgrade it)\n", name, name)
			}
			continue
		}
		mgr := mgrByName(filtered, matches[0].Source)
		if mgr == nil {
			fmt.Fprintf(stderr, "error: manager %s not in filtered set\n", matches[0].Source)
			return ExitErr
		}
		if upgradeCmdFor(mgr, name, *yesFlag) == nil {
			fmt.Fprintf(stderr, "error: %s cannot upgrade %s\n", mgr.Name(), name)
			return ExitErr
		}
		plans = append(plans, plan{pkg: matches[0], mgr: mgr})
	}
	if len(plans) == 0 {
		fmt.Fprintln(stderr, "nothing to upgrade")
		if ev != nil {
			return runEventPlan(ev, "upgrade", nil, *dryRunFlag, false, stderr)
		}
		return ExitOK
	}

	if *jsonFlag {
		steps := make([]planStep, 0, len(plans))
		for _, p := range plans {
			steps = append(steps, planStep{Manager: string(p.mgr.Name()), Name: p.pkg.Name, Command: cmdArgs(upgradeCmdFor(p.mgr, p.pkg.Name, *yesFlag))})
		}
		if err := emitPlanJSON(stdout, version, "upgrade", steps); err != nil {
			fmt.Fprintf(stderr, "error: encoding JSON: %v\n", err)
			return ExitErr
		}
		return ExitOK
	}

	if ev != nil {
		grp := nextGroup()
		steps := make([]eventStep, 0, len(plans))
		for _, p := range plans {
			steps = append(steps, eventStep{
				plan: eventPlanStep{Manager: string(p.mgr.Name()), Name: p.pkg.Name},
				cmd:  upgradeCmdFor(p.mgr, p.pkg.Name, *yesFlag),
				after: func() {
					invalidateAfterWrite(p.mgr, []model.Package{p.pkg}, nil)
					_ = snapshot.AppendHistory(snapshot.HistoryItem{
						Group: grp, Time: time.Now(), Op: snapshot.OpUpgrade,
						Source: p.mgr.Name(), Name: p.pkg.Name,
					})
				},
			})
		}
		return runEventPlan(ev, "upgrade", steps, *dryRunFlag, false, stderr)
	}

	for _, p := range plans {
		if _, err := withPrivilege(upgradeCmdFor(p.mgr, p.pkg.Name, *yesFlag)); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return ExitErr
		}
	}

	fmt.Fprintln(stdout, st.title("Upgrade plan"))
	for _, p := range plans {
		cmd := upgradeCmdFor(p.mgr, p.pkg.Name, *yesFlag)
		fmt.Fprintf(stdout, "  %s  %s\n", st.mgrName(p.mgr.Name()), p.pkg.Name)
		fmt.Fprintln(stdout, "      "+st.dim(displayCmd(cmd)))
	}

	if *dryRunFlag {
		fmt.Fprintln(stdout, st.dim("(dry-run; nothing executed)"))
		return ExitOK
	}

	if !*yesFlag {
		if ok, code := confirmProceed(st, r, stdout, stderr); !ok {
			return code
		}
	}

	grp := nextGroup()
	for i, p := range plans {
		label := p.pkg.Name + " (" + string(p.mgr.Name()) + ")"
		if !*quietFlag {
			fmt.Fprintln(stderr, st.accent(":: ")+stepPrefix(i, len(plans))+"upgrading "+st.paint(p.pkg.Name, st.pal.White, true)+st.dim(" via "+string(p.mgr.Name())))
		}
		cmd := upgradeCmdFor(p.mgr, p.pkg.Name, *yesFlag)
		took, err := runStep(cmd, label, st, stderr, *quietFlag)
		if err != nil {
			fmt.Fprintf(stderr, "%s %s %s\n", st.bad("✗"), p.pkg.Name,
				st.dim("· "+string(p.mgr.Name())+" "+exitReason(err)+" after "+humanDuration(took)+" — its output is above"))
			return ExitErr
		}
		invalidateAfterWrite(p.mgr, []model.Package{p.pkg}, nil)
		_ = snapshot.AppendHistory(snapshot.HistoryItem{
			Group: grp, Time: time.Now(), Op: snapshot.OpUpgrade,
			Source: p.mgr.Name(), Name: p.pkg.Name,
		})
		if !*quietFlag {
			fmt.Fprintf(stderr, "%s %s %s\n", st.ok("✓"),
				st.paint(p.pkg.Name, st.pal.White, true), st.dim("upgraded · "+humanDuration(took)))
		}
	}
	return ExitOK
}

func upgradeCmdFor(mgr manager.Manager, name string, yes bool) *exec.Cmd {
	if yes {
		if ni, ok := mgr.(manager.NonInteractiveUpgrader); ok {
			if cmd := ni.UpgradeCmdYes(name); cmd != nil {
				return cmd
			}
		}
	}
	if up, ok := mgr.(manager.Upgrader); ok {
		return up.UpgradeCmd(name)
	}
	return nil
}

// runUpgradeAll runs each available manager's bulk upgrade command — the
// `gpk upgrade` / `-Syu` "bring everything up to date" path. A failure in one
// manager doesn't stop the others.
func runUpgradeAll(ev *eventRun, filtered []manager.Manager, yes, dryRun, quiet, jsonMode bool, version string, st *styler, r *bufio.Reader, stdout, stderr io.Writer) int {
	holds := snapshot.LoadHolds()
	var rows []groupedCmd
	for _, m := range filtered {
		if !m.Available() {
			continue
		}
		b, ok := m.(manager.BulkUpgrader)
		if !ok {
			continue
		}
		held := snapshot.HeldNames(holds, m.Name())
		var cmd *exec.Cmd
		var detail []string
		if ig, ok := m.(manager.IgnoringBulkUpgrader); ok && len(held) > 0 {
			cmd = ig.UpgradeAllCmdIgnoring(yes, held)
			detail = []string{st.dim("holding: " + strings.Join(held, " "))}
		} else if len(held) > 0 {
			// This manager's bulk upgrade can't exclude held packages, so skip
			// it rather than upgrade one; the rest upgrade individually.
			fmt.Fprintln(stderr, st.warn("skipping "+string(m.Name())+": can't hold "+strings.Join(held, " ")+" in a bulk upgrade (use `gpk upgrade <pkg>` for the others)"))
			continue
		} else {
			cmd = b.UpgradeAllCmd(yes)
		}
		if cmd == nil {
			continue
		}
		rows = append(rows, groupedCmd{mgr: m, cmd: cmd, detail: detail})
	}
	if len(rows) == 0 {
		fmt.Fprintln(stderr, "no installed managers support bulk upgrade")
		if ev != nil {
			return runEventPlan(ev, "upgrade", nil, dryRun, true, stderr)
		}
		return ExitOK
	}
	if jsonMode {
		steps := make([]planStep, 0, len(rows))
		for _, row := range rows {
			steps = append(steps, planStep{Manager: string(row.mgr.Name()), Command: cmdArgs(row.cmd)})
		}
		if err := emitPlanJSON(stdout, version, "upgrade", steps); err != nil {
			fmt.Fprintf(stderr, "error: encoding JSON: %v\n", err)
			return ExitErr
		}
		return ExitOK
	}
	grp := nextGroup()
	if ev != nil {
		steps := make([]eventStep, 0, len(rows))
		for _, row := range rows {
			steps = append(steps, eventStep{
				plan: eventPlanStep{Manager: string(row.mgr.Name())},
				cmd:  row.cmd,
				after: func() {
					invalidateAfterWrite(row.mgr, nil, nil)
					recordUpgradeAll(grp, row.mgr)
				},
			})
		}
		// Like the terminal run, one manager failing doesn't stop the others.
		return runEventPlan(ev, "upgrade", steps, dryRun, true, stderr)
	}
	for i := range rows {
		rows[i].after = func() { recordUpgradeAll(grp, rows[i].mgr) }
	}
	return executeGrouped("Upgrade everything", "upgrade", rows, dryRun, yes, quiet, st, r, stdout, stderr)
}

// recordUpgradeAll logs a manager's bulk upgrade. It carries no versions, so
// `gpk undo` says it can't take it back instead of undoing something older.
func recordUpgradeAll(group int64, m manager.Manager) {
	_ = snapshot.AppendHistory(snapshot.HistoryItem{
		Group: group, Time: time.Now(), Op: snapshot.OpUpgrade,
		Source: m.Name(), Name: "all packages",
	})
}
