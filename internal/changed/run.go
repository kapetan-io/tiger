package changed

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/kapetan-io/tiger/internal/callinventory"
	"github.com/kapetan-io/tiger/internal/command"
	"github.com/kapetan-io/tiger/internal/revision"
)

const synopsis = "tiger changed [-C dir] [--format text|markdown|json] <base>"

const Usage = "  " + synopsis + `
      print, for each function, the calls it started or stopped making since
      the merge base of <base> and HEAD; flags go before <base>; exit 0 for
      any report, 2 when no report can be produced
`

func Run(args []string, streams command.Streams) int {
	flags := flag.NewFlagSet("tiger changed", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	chdir := flags.String("C", ".", "run as if tiger was started in this directory")
	format := flags.String("format", "text", "report format: text, markdown or json")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			err = errors.New("usage: " + synopsis)
		}
		return changedFailure(streams, err)
	}
	if flags.NArg() == 0 {
		return changedFailure(streams, errors.New(
			"expected a base revision, as in: tiger changed [-C dir] <base>"))
	}
	if flags.NArg() > 1 {
		return changedFailure(streams, fmt.Errorf(
			"%q comes after the base revision; put flags before it, "+
				"as in: tiger changed [-C dir] <base>",
			flags.Arg(1)))
	}
	if *format != "text" && *format != "markdown" && *format != "json" {
		return changedFailure(streams, fmt.Errorf(
			"unknown format %q; the formats are: text, markdown, json", *format))
	}
	repo, err := revision.Open(*chdir)
	if err != nil {
		return changedFailure(streams, err)
	}
	rev, err := repo.Compare(flags.Arg(0))
	if err != nil {
		return changedFailure(streams, err)
	}
	file := callinventory.NewReachFile(*chdir)
	report, compared := compareRevisions(*chdir, &rev, file, streams)
	if !compared {
		return command.ExitOperational
	}
	if err := file.SaveError(); err != nil {
		fmt.Fprintf(streams.Stderr, "tiger changed: cannot save the standard library reach file, "+
			"so every run rebuilds it: %v\n", err)
	}
	if *format == "markdown" {
		fmt.Fprint(streams.Stdout, report.Markdown(&rev))
		return command.ExitClean
	}
	if *format == "json" {
		data, err := report.JSON(&rev)
		if err != nil {
			return changedFailure(streams, err)
		}
		if _, err := streams.Stdout.Write(data); err != nil {
			return changedFailure(streams, err)
		}
		return command.ExitClean
	}
	fmt.Fprint(streams.Stdout, report.Text(&rev))
	return command.ExitClean
}

type baseSide struct {
	inventory  callinventory.Inventory
	err        error
	loadFailed bool
}

func compareRevisions(
	dir string, rev *revision.Comparison, file *callinventory.ReachFile, streams command.Streams,
) (Report, bool) {
	headLabel := "head (" + revision.Short(rev.Head) + ")"
	var group sync.WaitGroup
	var base baseSide
	group.Go(func() { base = loadBase(rev, file) })
	head, headErr := callinventory.LoadWith(dir, file)
	group.Wait()
	if headErr != nil {
		loadFailure(streams, headLabel, headErr)
		return Report{}, false
	}
	if len(head.Packages) == 0 {
		changedFailure(streams, noPackages(&head, headLabel))
		return Report{}, false
	}
	if base.loadFailed {
		loadFailure(streams, "base ("+revision.Short(rev.MergeBase)+")", base.err)
		return Report{}, false
	}
	if base.err != nil {
		changedFailure(streams, base.err)
		return Report{}, false
	}
	return Compare(&Sides{Base: base.inventory, Head: head}), true
}

func loadFailure(streams command.Streams, side string, err error) {
	line := strings.Join(strings.Fields(err.Error()), " ")
	fmt.Fprintf(streams.Stderr, "tiger changed: cannot load the Go packages at %s: %s\n", side,
		line)
}

func loadBase(rev *revision.Comparison, file *callinventory.ReachFile) baseSide {
	tree, err := rev.Extract()
	if err != nil {
		return baseSide{err: err}
	}
	inventory, err := loadTree(&tree, file)
	return baseSide{
		inventory:  inventory,
		err:        errors.Join(err, tree.Close()),
		loadFailed: err != nil,
	}
}

func loadTree(
	tree *revision.Tree, file *callinventory.ReachFile,
) (callinventory.Inventory, error) {
	if !tree.Present {
		return callinventory.Inventory{}, nil
	}
	treeFile, err := file.For(tree.Dir)
	if err != nil {
		return callinventory.Inventory{}, err
	}
	return callinventory.LoadWith(tree.Dir, treeFile)
}

func noPackages(inv *callinventory.Inventory, label string) error {
	if inv.LoadError != "" {
		return fmt.Errorf("no Go package loads at %s: %s", label, inv.LoadError)
	}
	return fmt.Errorf("no Go packages found at %s", label)
}

func changedFailure(streams command.Streams, err error) int {
	line := strings.Join(strings.Fields(err.Error()), " ")
	fmt.Fprintf(streams.Stderr, "tiger changed: %s\n", line)
	return command.ExitOperational
}
