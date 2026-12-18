// Package changedtests reports the test functions that existed at the merge
// base of a base ref and HEAD and that the working tree modifies or deletes.
package changedtests

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/kapetan-io/tiger/internal/command"
	"github.com/kapetan-io/tiger/internal/revision"
)

const synopsis = "tiger changed-tests [-C dir] [--format text|json] <base>"

const Usage = "  " + synopsis + `
      list the test functions that existed at the merge base of <base> and
      HEAD and are modified or deleted in the working tree, in the module at
      the run directory and every nested module below it; a nested module it
      cannot read is named; flags go before <base>; exit 0 for any report, 2
      when no report can be produced
`

func Run(args []string, streams command.Streams) int {
	flags := flag.NewFlagSet("tiger changed-tests", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	chdir := flags.String("C", ".", "run as if tiger was started in this directory")
	format := flags.String("format", "text", "report format: text or json")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			err = errors.New("usage: " + synopsis)
		}
		return failure(streams, err)
	}
	if flags.NArg() == 0 {
		return failure(streams, errors.New(
			"expected a base revision, as in: tiger changed-tests [-C dir] <base>"))
	}
	if flags.NArg() > 1 {
		return failure(streams, fmt.Errorf(
			"%q comes after the base revision; put flags before it, "+
				"as in: tiger changed-tests [-C dir] <base>",
			flags.Arg(1)))
	}
	if *format != "text" && *format != "json" {
		return failure(streams, fmt.Errorf(
			"unknown format %q; the formats are: text, json", *format))
	}
	repo, err := revision.Open(*chdir)
	if err != nil {
		return failure(streams, err)
	}
	rev, err := repo.Compare(flags.Arg(0))
	if err != nil {
		return failure(streams, err)
	}
	report, compared := compareRevisions(*chdir, &rev, streams)
	if !compared {
		return command.ExitOperational
	}
	if *format == "json" {
		data, err := report.JSON(&rev)
		if err != nil {
			return failure(streams, err)
		}
		if _, err := streams.Stdout.Write(data); err != nil {
			return failure(streams, err)
		}
		return command.ExitClean
	}
	fmt.Fprint(streams.Stdout, report.Text(&rev))
	return command.ExitClean
}

func compareRevisions(
	dir string, rev *revision.Comparison, streams command.Streams,
) (Report, bool) {
	head, err := readTests(runDir{path: dir, enclosing: true})
	if err == nil && len(head.modules.Read) == 0 && len(head.modules.Unread) == 0 {
		err = fmt.Errorf("no go.mod in %s, any directory above it or any directory below it", dir)
	}
	if err != nil {
		readFailure(streams, "head ("+revision.Short(rev.Head)+")", err)
		return Report{}, false
	}
	base, read := readBase(rev, streams)
	if !read {
		return Report{}, false
	}
	modules := moduleSides{base: base.modules, head: head.modules}
	report := changedTests(sides{
		base: base.tests.outside(&modules),
		head: head.tests.outside(&modules),
	})
	report.Unread = modules.unread()
	return report, true
}

func readBase(rev *revision.Comparison, streams command.Streams) (revisionTests, bool) {
	extracted, err := rev.Extract()
	if err != nil {
		failure(streams, err)
		return revisionTests{}, false
	}
	read, err := readTree(&extracted)
	if err != nil {
		readFailure(streams, "base ("+revision.Short(rev.MergeBase)+")",
			errors.Join(err, extracted.Close()))
		return revisionTests{}, false
	}
	if err := extracted.Close(); err != nil {
		failure(streams, err)
		return revisionTests{}, false
	}
	return read, true
}

func readTree(extracted *revision.Tree) (revisionTests, error) {
	if info, err := os.Stat(extracted.Dir); err != nil || !info.IsDir() {
		return revisionTests{}, nil
	}
	return readTests(runDir{path: extracted.Dir, enclosing: extracted.Present})
}

func readFailure(streams command.Streams, side string, err error) {
	line := strings.Join(strings.Fields(err.Error()), " ")
	fmt.Fprintf(streams.Stderr, "tiger changed-tests: cannot read the tests at %s: %s\n", side,
		line)
}

func failure(streams command.Streams, err error) int {
	line := strings.Join(strings.Fields(err.Error()), " ")
	fmt.Fprintf(streams.Stderr, "tiger changed-tests: %s\n", line)
	return command.ExitOperational
}
