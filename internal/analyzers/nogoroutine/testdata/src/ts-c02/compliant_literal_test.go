// Function literals count as functions: a Wait that follows the Go in the
// literal around it, or in a function around that, waits for it, whoever
// calls the literal. So does a Wait after the Go in a literal that runs before
// the call holding it returns: a literal called where it is written, a saved
// literal that is called while the variable holds it, a t.Run or b.Run body
// that does not call t.Parallel, or a parallel subtest that a subtest's body
// starts on that subtest's own t. A literal that returns an error before its
// Wait counts on the caller's branch where that error is nil when the other
// branch returns the error or fails the test, and counts when the caller
// returns the call's result or its named error result, handing the error up.
// A Go that runs in a parallel subtest is waited by a Wait in that subtest, or
// after the t.Run of a subtest that never calls t.Parallel and on whose t the
// parallel subtest was started, since that t.Run returns only once its
// parallel subtests finish; a Go that runs before the subtest calls t.Parallel
// is waited after its t.Run, and so is one in a body the check cannot show
// pauses, or in a test that also waits in t.Cleanup.
package fixture

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"testing/synctest"

	"golang.org/x/sync/errgroup"
)

var errStop = errors.New("stop")

func ignore(func()) {}

func TestLoopInSubtest(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var wg sync.WaitGroup
		for i := 0; i < 3; i++ {
			wg.Go(func() { _ = i })
		}
		wg.Wait()
	})
}

func TestWaitInSubtest(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var wg sync.WaitGroup
		wg.Go(func() {})
		wg.Wait()
	})
}

func TestDeferredWaitInSubtest(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var wg sync.WaitGroup
		defer wg.Wait()
		wg.Go(func() {})
	})
}

func TestDeferredWaitAfterGoInSubtest(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var wg sync.WaitGroup
		wg.Go(func() {})
		defer wg.Wait()
	})
}

func TestWaitInSynctest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var wg sync.WaitGroup
		wg.Go(func() {})
		wg.Wait()
	})
}

// TestOuterGroupInSubtest declares the group in the test function and both
// starts and waits on it inside the subtest.
func TestOuterGroupInSubtest(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		wg.Go(func() {})
		wg.Wait()
	})
}

// TestWaitAfterSubtest starts inside the subtest and waits after it returns.
func TestWaitAfterSubtest(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		wg.Go(func() {})
	})
	wg.Wait()
}

// TestWaitInEnclosingLiteral starts in an inner literal and waits in the
// literal around it, after the inner one runs.
func TestWaitInEnclosingLiteral(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var wg sync.WaitGroup
		t.Run("y", func(t *testing.T) {
			wg.Go(func() {})
		})
		wg.Wait()
	})
}

// TestParallelSubtestWaits waits in its own literal; compare
// TestParallelSubtestOnTestGroup in failure_literal_test.go.
func TestParallelSubtestWaits(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		t.Parallel()
		var wg sync.WaitGroup
		wg.Go(func() {})
		wg.Wait()
	})
}

// TestGroupInsideGoroutine waits on a second group inside a goroutine of the
// first, and the first is waited by the test.
func TestGroupInsideGoroutine(t *testing.T) {
	var g errgroup.Group
	g.Go(func() error {
		var wg sync.WaitGroup
		wg.Go(func() {})
		wg.Wait()
		return nil
	})
	_ = g.Wait()
}

// TestWaitAroundOwnGoroutine starts from inside a goroutine of the group and
// waits after that goroutine starts, so the Wait covers both.
func TestWaitAroundOwnGoroutine(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var wg sync.WaitGroup
		wg.Go(func() {
			wg.Go(func() {})
		})
		wg.Wait()
	})
}

func TestSavedAndCalled(t *testing.T) {
	run := func() {
		var wg sync.WaitGroup
		wg.Go(func() {})
		wg.Wait()
	}
	run()
}

func TestSavedAndCalledOuterGroup(t *testing.T) {
	var wg sync.WaitGroup
	run := func() {
		wg.Go(func() {})
		wg.Wait()
	}
	run()
}

// TestSavedNeverCalled waits after the Go in the same literal, so the start
// is waited however the literal is called, or if it never is.
func TestSavedNeverCalled(t *testing.T) {
	var wg sync.WaitGroup
	run := func() {
		wg.Go(func() {})
		wg.Wait()
	}
	_ = run
}

func TestPassedAndNotCalled(t *testing.T) {
	ignore(func() {
		var wg sync.WaitGroup
		wg.Go(func() {})
		wg.Wait()
	})
}

// TestErrorBeforeWaitInLiteral returns a non-nil error before the Wait, which
// is the failure path and needs no Wait.
func TestErrorBeforeWaitInLiteral(t *testing.T) {
	run := func() error {
		var wg sync.WaitGroup
		wg.Go(func() {})
		if testing.Short() {
			return errStop
		}
		wg.Wait()
		return nil
	}
	_ = run()
}

// TestNamedErrorSetBeforeWaitInLiteral returns its named error result after
// setting it, which is the failure path and needs no Wait.
func TestNamedErrorSetBeforeWaitInLiteral(t *testing.T) {
	run := func() (err error) {
		var wg sync.WaitGroup
		wg.Go(func() {})
		if testing.Short() {
			err = errStop
			return err
		}
		wg.Wait()
		return nil
	}
	_ = run()
}

type subtestHolder struct {
	wg sync.WaitGroup
}

// runAll starts and waits on a field group inside a subtest of an unexported
// method.
func (h *subtestHolder) runAll(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		h.wg.Go(func() {})
		h.wg.Wait()
	})
}

func TestTryGoInSubtest(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var g errgroup.Group
		if !g.TryGo(func() error { return nil }) {
			return
		}
		_ = g.Wait()
	})
}

func TestDeferredLiteralWaitInSubtest(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var wg sync.WaitGroup
		defer func() { wg.Wait() }()
		wg.Go(func() {})
	})
}

// TestSelectThenWaitInSubtest waits after a select in the subtest, on every
// path.
func TestSelectThenWaitInSubtest(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		ctx := context.Background()
		var wg sync.WaitGroup
		wg.Go(func() {})
		select {
		case <-ctx.Done():
		default:
		}
		wg.Wait()
	})
}

var runPackageLiteral = func() {
	var wg sync.WaitGroup
	wg.Go(func() {})
	wg.Wait()
}

// TestWaitOnlyInLaterSubtest waits in a subtest after the Go. t.Run runs a
// literal that does not call t.Parallel before it returns, so the Wait runs.
func TestWaitOnlyInLaterSubtest(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		wg.Wait()
	})
}

// BenchmarkWaitInLaterRun is the same shape through b.Run.
func BenchmarkWaitInLaterRun(b *testing.B) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	b.Run("x", func(b *testing.B) {
		wg.Wait()
	})
}

// TestSavedWaitCalledLater saves a literal that waits and calls it after the
// Go.
func TestSavedWaitCalledLater(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() { wg.Wait() }
	wg.Go(func() {})
	wait()
}

// TestSavedWaitDeclaredWithVar is the same through a var declaration.
func TestSavedWaitDeclaredWithVar(t *testing.T) {
	var wg sync.WaitGroup
	var wait = func() { wg.Wait() }
	wg.Go(func() {})
	wait()
}

// TestSavedWaitInSubtest calls a saved waiting literal from a subtest after
// the Go.
func TestSavedWaitInSubtest(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() { wg.Wait() }
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		wait()
	})
}

// TestSavedWaitCalledOnEveryBranch calls the saved literal on both branches.
func TestSavedWaitCalledOnEveryBranch(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() { wg.Wait() }
	wg.Go(func() {})
	if testing.Short() {
		wait()
		return
	}
	wait()
}

// TestNestedSubtestWaits waits two subtests down, after the Go.
func TestNestedSubtestWaits(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		t.Run("y", func(t *testing.T) {
			wg.Wait()
		})
	})
}

// TestParallelInNestedSubtestWaits waits in the outer subtest, which runs
// before t.Run returns; only the inner subtest is parallel.
func TestParallelInNestedSubtestWaits(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		t.Run("y", func(t *testing.T) {
			t.Parallel()
		})
		wg.Wait()
	})
}

// TestSelfCallingSavedLiteral calls a saved literal that calls itself.
func TestSelfCallingSavedLiteral(t *testing.T) {
	var wg sync.WaitGroup
	var wait func(int)
	wait = func(n int) {
		if n > 0 {
			wait(n - 1)
		}
		wg.Wait()
	}
	wg.Go(func() {})
	wait(1)
}

// TestSavedSubtestWaits passes a saved subtest body to t.Run after the Go.
func TestSavedSubtestWaits(t *testing.T) {
	var wg sync.WaitGroup
	body := func(t *testing.T) { wg.Wait() }
	wg.Go(func() {})
	t.Run("x", body)
}

// TestSavedWaitWrittenAfterGo saves the waiting literal after the Go and calls
// it.
func TestSavedWaitWrittenAfterGo(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	wait := func() { wg.Wait() }
	wait()
}

// TestDeferredSavedWait defers the saved waiting literal before the Go.
func TestDeferredSavedWait(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() { wg.Wait() }
	defer wait()
	wg.Go(func() {})
}

// TestErrgroupWaitInSubtest waits on an errgroup in a later subtest.
func TestErrgroupWaitInSubtest(t *testing.T) {
	var g errgroup.Group
	g.Go(func() error { return nil })
	t.Run("x", func(t *testing.T) {
		if err := g.Wait(); err != nil {
			t.Error(err)
		}
	})
}

// TestSubtestResultChecked waits in a subtest whose result picks the branch.
func TestSubtestResultChecked(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	if !t.Run("x", func(t *testing.T) { wg.Wait() }) {
		return
	}
}

// TestDeferredWaitInLaterSubtest defers the Wait inside a subtest after the Go.
func TestDeferredWaitInLaterSubtest(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		defer wg.Wait()
		t.Log("x")
	})
}

// TestWaitAsArgumentBeforeCall waits in an argument followed by another call
// in the same statement.
func TestWaitAsArgumentBeforeCall(t *testing.T) {
	var g errgroup.Group
	g.Go(func() error { return nil })
	_ = errors.Join(g.Wait(), errors.New("x"))
}

func runParallelCase(t *testing.T) {
	t.Run("case", func(t *testing.T) { t.Parallel() })
}

// TestHelperParallelOnOtherSubtest waits in a subtest whose helper makes a
// subtest of its own parallel, not the one it was handed.
func TestHelperParallelOnOtherSubtest(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		runParallelCase(t)
		wg.Wait()
	})
}

// TestWaitInUnnamedSubtestParams waits in subtests whose t is unnamed or
// blank, so neither can call t.Parallel.
func TestWaitInUnnamedSubtestParams(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(*testing.T) { wg.Wait() })
	t.Run("y", func(_ *testing.T) { wg.Wait() })
}

var runPackageSavedWait = func() {
	var wg sync.WaitGroup
	wait := func() { wg.Wait() }
	wg.Go(func() {})
	wait()
}

func recurseWithSubtest(t *testing.T, n int) {
	if n == 0 {
		return
	}
	recurseWithSubtest(t, n-1)
	recurseWithSubtest(t, n-1)
	recurseWithSubtest(t, n-1)
	recurseWithSubtest(t, n-1)
	recurseWithSubtest(t, n-1)
	recurseWithSubtest(t, n-1)
	recurseWithSubtest(t, n-1)
	recurseWithSubtest(t, n-1)
}

// TestWaitAfterRecursiveHelper hands the subtest's t to a helper that passes it
// to itself eight times, and none of them calls t.Parallel.
func TestWaitAfterRecursiveHelper(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		recurseWithSubtest(t, 3)
		wg.Wait()
	})
}

type parentSuite struct {
	*testing.T
}

// TestEmbeddedParallelOnOtherTest calls Parallel through a struct that embeds
// the parent's t, not the subtest's, so the subtest still runs before t.Run
// returns.
func TestEmbeddedParallelOnOtherTest(t *testing.T) {
	var wg sync.WaitGroup
	suite := parentSuite{t}
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		if testing.Short() {
			suite.Parallel()
		}
		wg.Wait()
	})
}

// TestStartAndSubtestWaitInExpired starts and waits inside the ctx.Done()
// case, with the Wait in a subtest run there.
func TestStartAndSubtestWaitInExpired(t *testing.T) {
	var wg sync.WaitGroup
	select {
	case <-t.Context().Done():
		wg.Go(func() {})
		t.Run("x", func(t *testing.T) { wg.Wait() })
	default:
	}
}

// TestWaitInParallelSubtestOneLevelDown waits in a parallel subtest of a
// subtest. The parallel subtest runs after "x" returns, but t.Run("x") does
// not return until it finishes, so the Wait runs before the test goes on.
func TestWaitInParallelSubtestOneLevelDown(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		t.Run("y", func(t *testing.T) {
			t.Parallel()
			wg.Wait()
		})
	})
}

// TestSavedWaitReassignedAfterCall replaces the saved literal only after it
// was called, so the call runs the literal that waits.
func TestSavedWaitReassignedAfterCall(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() { wg.Wait() }
	wg.Go(func() {})
	wait()
	wait = func() {}
	_ = wait
}

// TestWaitInParallelSubtestTwoLevelsDown waits in a parallel subtest of a
// parallel subtest of a plain subtest. t.Run("x") waits for both.
func TestWaitInParallelSubtestTwoLevelsDown(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		t.Run("y", func(t *testing.T) {
			t.Parallel()
			t.Run("z", func(t *testing.T) {
				t.Parallel()
				wg.Wait()
			})
		})
	})
}

// TestWaitInParallelSubtestFromCalledLiteral starts the parallel subtest on
// the plain subtest's t from a literal called where it is written.
func TestWaitInParallelSubtestFromCalledLiteral(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		func() {
			t.Run("y", func(t *testing.T) {
				t.Parallel()
				wg.Wait()
			})
		}()
	})
}

// TestSavedWaitAssignedLast replaces a literal that does not wait with one
// that does before the call.
func TestSavedWaitAssignedLast(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() {}
	wait = func() { wg.Wait() }
	wg.Go(func() {})
	wait()
}

// TestWaitInParallelSubtestOnAliasOfSubtest starts the parallel subtest on a
// copy of the plain subtest's t, which is the same subtest.
func TestWaitInParallelSubtestOnAliasOfSubtest(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		inner := t
		inner.Run("y", func(t *testing.T) {
			t.Parallel()
			wg.Wait()
		})
	})
}

// TestWaitInParallelSubtestStartedFromPlainSubtest starts the parallel
// subtest on the outer subtest's t from inside a plain subtest of it.
// t.Run("x") still waits for it.
func TestWaitInParallelSubtestStartedFromPlainSubtest(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(outer *testing.T) {
		outer.Run("z", func(t *testing.T) {
			outer.Run("y", func(t *testing.T) {
				t.Parallel()
				wg.Wait()
			})
		})
	})
}

// TestWaitInDeferredParallelSubtest defers t.Run of a parallel subtest in a
// plain subtest. The deferred call starts it before "x" returns.
func TestWaitInDeferredParallelSubtest(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		defer t.Run("y", func(t *testing.T) {
			t.Parallel()
			wg.Wait()
		})
	})
}

// TestSavedWaitReplacementSkippedByGoto jumps over the replacement, so the
// call runs the literal that waits.
func TestSavedWaitReplacementSkippedByGoto(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() { wg.Wait() }
	wg.Go(func() {})
	goto call
	wait = func() {}
call:
	wait()
}

// TestSavedWaitDeclaredWithoutValue declares the variable with no value,
// assigns the waiting literal, and replaces it only after the call.
func TestSavedWaitDeclaredWithoutValue(t *testing.T) {
	var wg sync.WaitGroup
	var wait func()
	wait = func() { wg.Wait() }
	wg.Go(func() {})
	wait()
	wait = func() {}
	_ = wait
}

// TestDeferredSavedWaitReplacedAfterDefer defers the saved literal while it
// waits. The defer keeps that value, so replacing it later does not matter.
func TestDeferredSavedWaitReplacedAfterDefer(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() { wg.Wait() }
	defer wait()
	wait = func() {}
	_ = wait
	wg.Go(func() {})
}

// TestWaitInParallelSubtestFromSavedLiteralInSubtest saves the literal inside
// the subtest body, so each run's literal holds that run's t.
func TestWaitInParallelSubtestFromSavedLiteralInSubtest(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		start := func() {
			t.Run("y", func(t *testing.T) {
				t.Parallel()
				wg.Wait()
			})
		}
		start()
	})
}

// calledLiteralErrorReturned returns the literal's error, so the path where
// the literal skipped its Wait is this function's failure path.
func calledLiteralErrorReturned() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	if err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}(); err != nil {
		return err
	}
	return nil
}

// calledLiteralErrorPassedUp hands the literal's error straight to its caller.
func calledLiteralErrorPassedUp() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	return func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
}

// TestCalledLiteralErrorFails fails the test on the literal's error.
func TestCalledLiteralErrorFails(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	if err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}(); err != nil {
		t.Fatal(err)
	}
}

// TestSavedLiteralErrorCheckedLater checks the saved literal's error in a
// later statement, with the nil comparison written the other way round.
func TestSavedLiteralErrorCheckedLater(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	run := func() (int, error) {
		if testing.Short() {
			return 0, context.Canceled
		}
		wg.Wait()
		return 1, nil
	}
	_, err := run()
	if err == nil {
		return
	}
	t.Fatalf("run: %v", err)
}

// TestCalledLiteralErrorCompared compares the call itself with nil.
func TestCalledLiteralErrorCompared(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	if func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}() != nil {
		t.FailNow()
	}
}

// TestVarLiteralErrorFails binds the literal's error with var and fails the
// test on it.
func TestVarLiteralErrorFails(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	var err = func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
	if err != nil {
		t.Fatal(err)
	}
}

// TestReassignedLiteralErrorFails assigns the literal's error to a variable
// declared earlier and fails the test on it.
func TestReassignedLiteralErrorFails(t *testing.T) {
	var wg sync.WaitGroup
	var err error
	wg.Go(func() {})
	err = func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
	if err != nil {
		t.Fatal(err)
	}
}

// TestLiteralErrorFailsInSwitch fails the test on the literal's error from a
// switch case.
func TestLiteralErrorFailsInSwitch(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
	switch {
	case err != nil:
		t.Fatal(err)
	}
}

// TestLiteralErrorFailsWithOr fails the test when the literal's error is
// non-nil or a second condition holds.
func TestLiteralErrorFailsWithOr(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	if err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}(); err != nil || testing.Verbose() {
		t.Fatal(err)
	}
}

// TestLiteralErrorFailsInSubtest starts and waits inside one subtest body.
func TestLiteralErrorFailsInSubtest(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var wg sync.WaitGroup
		wg.Go(func() {})
		if err := func() error {
			if testing.Short() {
				return context.Canceled
			}
			wg.Wait()
			return nil
		}(); err != nil {
			t.Fatal(err)
		}
	})
}

// TestLiteralCallErrorFails runs a literal that returns another call's error
// before its Wait.
func TestLiteralCallErrorFails(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	if err := func() error {
		if err := context.Background().Err(); err != nil {
			return err
		}
		wg.Wait()
		return nil
	}(); err != nil {
		t.Fatal(err)
	}
}

// TestErrgroupLiteralErrorFails returns the errgroup's Wait from the literal.
func TestErrgroupLiteralErrorFails(t *testing.T) {
	var g errgroup.Group
	g.Go(func() error { return nil })
	if err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		return g.Wait()
	}(); err != nil {
		t.Fatal(err)
	}
}

// TestNestedLiteralErrorFails passes an inner literal's error up through an
// outer literal and fails the test on it.
func TestNestedLiteralErrorFails(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	if err := func() error {
		return func() error {
			if testing.Short() {
				return context.Canceled
			}
			wg.Wait()
			return nil
		}()
	}(); err != nil {
		t.Fatal(err)
	}
}

// calledLiteralErrorJoinedAfterWait waits first, then wraps a literal's
// error in its return.
func calledLiteralErrorJoinedAfterWait() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	wg.Wait()
	return errors.Join(func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}())
}

// calledLiteralErrorWrapped wraps the literal's error on the way up.
func calledLiteralErrorWrapped() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	if err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}(); err != nil {
		return errors.Join(errStop, err)
	}
	return nil
}

// deferredWaitAroundReturnedLiteral waits in a defer, so the literal's error
// path is waited for however the return wraps it.
func deferredWaitAroundReturnedLiteral() error {
	var wg sync.WaitGroup
	defer wg.Wait()
	wg.Go(func() {})
	return errors.Join(errStop, func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}())
}

// namedLiteralErrorHandedUp hands the literal's error up through a bare
// return of the named result.
func namedLiteralErrorHandedUp() (err error) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	err = func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
	return
}

// namedLiteralErrorReturnedBare returns the named result on the branch where
// it holds the literal's error.
func namedLiteralErrorReturnedBare() (err error) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	if err = func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}(); err != nil {
		return
	}
	return nil
}

// TestTryGoLiteralErrorDropped needs a Wait on only some path after TryGo,
// and the literal waits on its nil path.
func TestTryGoLiteralErrorDropped(t *testing.T) {
	var g errgroup.Group
	g.TryGo(func() error { return nil })
	_ = func() error {
		if testing.Short() {
			return context.Canceled
		}
		_ = g.Wait()
		return nil
	}()
}

// literalErrorWrappedIntoNamedResult wraps the literal's error into another
// named result and returns it.
func literalErrorWrappedIntoNamedResult() (failure error) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
	if err != nil {
		failure = errors.Join(errStop, err)
		return
	}
	return nil
}

func passError(err error) error {
	return err
}

// shadowedLiteralErrorReturned wraps the literal's error into a
// shadowing err and returns it through a call.
func shadowedLiteralErrorReturned() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
	if err != nil {
		err := fmt.Errorf("run: %w", err)
		return passError(err)
	}
	return nil
}

// literalErrorRedeclaredWithCount redeclares err with a second
// variable and returns the wrapped error through a call.
func literalErrorRedeclaredWithCount() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
	if err != nil {
		n, err := 1, fmt.Errorf("x: %w", err)
		_ = n
		return passError(err)
	}
	return nil
}

// literalErrorWrappedIntoLocal keeps the wrapped error in a new
// local and returns it joined with another.
func literalErrorWrappedIntoLocal() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
	if err != nil {
		wrapped := fmt.Errorf("run: %w", err)
		return errors.Join(wrapped, errStop)
	}
	return nil
}

// literalErrorWrappedIntoVar keeps the wrapped error in a var and
// returns it through a call.
func literalErrorWrappedIntoVar() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
	if err != nil {
		var wrapped = fmt.Errorf("run: %w", err)
		return passError(wrapped)
	}
	return nil
}

// literalErrorAppended appends the literal's error to a slice
// and returns the joined slice.
func literalErrorAppended() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	var errs []error
	errs = append(errs, func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}())
	return errors.Join(errs...)
}

// literalErrorWrappedInReturn wraps the call itself in the returned
// error.
func literalErrorWrappedInReturn() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	return fmt.Errorf("x: %w", func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}())
}

// literalErrorAliased copies the literal's error into another
// variable and checks that one.
func literalErrorAliased() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
	e := err
	if e != nil {
		return e
	}
	return nil
}

// literalErrorReplacedWithNew returns a fresh error on the branch
// where the literal's error is not nil.
func literalErrorReplacedWithNew() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	if err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}(); err != nil {
		return errors.New("run failed")
	}
	return nil
}

// literalErrorWrappedBesideOther wraps the error into one of two
// variables assigned together and returns it.
func literalErrorWrappedBesideOther() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
	if err != nil {
		wrapped, other := fmt.Errorf("run: %w", err), errStop
		_ = other
		return errors.Join(wrapped)
	}
	return nil
}

type runError struct {
	err error
}

func (r *runError) Error() string {
	return r.err.Error()
}

type causeError interface {
	error
}

// literalErrorCopyReused reuses a copy of the literal's error for
// another error and still checks the original.
func literalErrorCopyReused() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
	var e error
	e = err
	e = context.Canceled
	_ = e
	if err != nil {
		return err
	}
	return nil
}

// literalErrorWrappedInCustomType wraps the literal's error in its own
// error type and returns it joined with another.
func literalErrorWrappedInCustomType() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
	if err != nil {
		wrapped := &runError{err: err}
		return errors.Join(wrapped, errStop)
	}
	return nil
}

// literalErrorInEmbeddingInterface binds the literal's error to an
// interface that embeds error.
func literalErrorInEmbeddingInterface() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	var err causeError = func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
	if err != nil {
		return err
	}
	return nil
}

// literalErrorInAny binds the literal's error to an any.
func literalErrorInAny() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	var v any = func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
	if v != nil {
		return errStop
	}
	return nil
}

// literalErrorCopiedTwice copies the literal's error twice and
// checks the last copy.
func literalErrorCopiedTwice() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
	e := err
	f := e
	if f != nil {
		return f
	}
	return nil
}

// TestSavedWaitReplacedBeforeNextPass replaces the saved literal only after
// the first pass called it, so every path out of the loop has run the
// literal that waits.
func TestSavedWaitReplacedBeforeNextPass(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() { wg.Wait() }
	wg.Go(func() {})
	for {
		wait()
		wait = func() {}
		if testing.Short() {
			break
		}
	}
}

// TestSavedWaitCalledFromLiteralBeforeNextPass calls the saved literal from a
// literal called where it is written; the first pass holds the literal that
// waits, so every path out of the loop has waited.
func TestSavedWaitCalledFromLiteralBeforeNextPass(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() { wg.Wait() }
	wg.Go(func() {})
	for {
		func() { wait() }()
		wait = func() {}
		if testing.Short() {
			break
		}
	}
}

// TestSavedWaitCalledFromTwoLiteralsBeforeNextPass calls the saved literal
// from a literal two levels deep, each called where it is written; the first
// pass holds the literal that waits.
func TestSavedWaitCalledFromTwoLiteralsBeforeNextPass(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() { wg.Wait() }
	wg.Go(func() {})
	for {
		func() {
			func() { wait() }()
		}()
		wait = func() {}
		if testing.Short() {
			break
		}
	}
}

// TestSavedWaitCalledFromSubtestBeforeNextPass calls the saved literal from a
// subtest body that does not call t.Parallel, which runs before t.Run returns;
// the first pass holds the literal that waits.
func TestSavedWaitCalledFromSubtestBeforeNextPass(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() { wg.Wait() }
	wg.Go(func() {})
	for {
		t.Run("x", func(t *testing.T) { wait() })
		wait = func() {}
		if testing.Short() {
			break
		}
	}
}

// TestSavedWaitCalledThroughVariableInCalledLiteral calls the saved literal
// through a reassigned variable declared in a literal called where it is
// written. Both variables are followed path by path, and wait is declared
// before inner, so a call of inner sees the literal wait holds on the path.
// The first pass holds the literal that waits.
func TestSavedWaitCalledThroughVariableInCalledLiteral(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() { wg.Wait() }
	wg.Go(func() {})
	for {
		func() {
			inner := func() {}
			inner = func() { wait() }
			inner()
		}()
		wait = func() {}
		if testing.Short() {
			break
		}
	}
}

// TestSavedWaitReplacedBeforeNextPassInCalledLiteralUsingFour loops in a
// literal called where it is written, which uses all four variables the
// function around it follows. The literal's own wait is followed first, so it
// is followed path by path, and fourth is not followed inside the literal. The
// first pass holds the literal that waits.
func TestSavedWaitReplacedBeforeNextPassInCalledLiteralUsingFour(t *testing.T) {
	var wg sync.WaitGroup
	first := func() { wg.Wait() }
	first = func() {}
	second := func() { wg.Wait() }
	second = func() {}
	third := func() { wg.Wait() }
	third = func() {}
	fourth := func() { wg.Wait() }
	fourth = func() {}
	wg.Go(func() {})
	func() {
		wait := func() { wg.Wait() }
		for {
			wait()
			wait = func() {}
			first()
			second()
			third()
			fourth()
			if testing.Short() {
				break
			}
		}
	}()
}

// TestSavedWaitCalledFromCalledLiteral calls the saved literal from a literal
// called where it is written, after the last assignment.
func TestSavedWaitCalledFromCalledLiteral(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() {}
	wait = func() { wg.Wait() }
	wg.Go(func() {})
	func() { wait() }()
}

// TestSavedWaitReplacedInDeferredLiteral replaces the saved literal in a
// deferred literal, which runs only after the call.
func TestSavedWaitReplacedInDeferredLiteral(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() { wg.Wait() }
	defer func() { wait = func() {} }()
	wg.Go(func() {})
	wait()
}

// step is a function that returns the step to run next.
type step func() step

// TestSavedWaitCalledInItsReplacement replaces the saved literal with the
// value its own call returns, so the call runs the literal that waits.
func TestSavedWaitCalledInItsReplacement(t *testing.T) {
	var wg sync.WaitGroup
	var wait step = func() step {
		wg.Wait()
		return nil
	}
	wg.Go(func() {})
	wait = wait()
	_ = wait
}

// TestSavedSubtestBodyReplacedBeforeNextPass runs the saved subtest body that
// waits on the loop's first pass and replaces it afterwards, so every path
// out of the loop has run the body that waits.
func TestSavedSubtestBodyReplacedBeforeNextPass(t *testing.T) {
	var wg sync.WaitGroup
	body := func(t *testing.T) { wg.Wait() }
	wg.Go(func() {})
	for {
		t.Run("x", body)
		body = func(t *testing.T) {}
		if testing.Short() {
			break
		}
	}
}

// TestSavedParallelSubtestBodyReplacedBeforeRun replaces a parallel subtest
// body with a plain one that waits before t.Run, so the subtest runs before
// t.Run returns.
func TestSavedParallelSubtestBodyReplacedBeforeRun(t *testing.T) {
	var wg sync.WaitGroup
	body := func(t *testing.T) {
		t.Parallel()
		wg.Wait()
	}
	body = func(t *testing.T) { wg.Wait() }
	wg.Go(func() {})
	t.Run("x", body)
}

// TestSavedWaitReplacedBeforeNextPassInSubtest declares, starts and loops in
// a subtest body; the first pass calls the literal that waits.
func TestSavedWaitReplacedBeforeNextPassInSubtest(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var wg sync.WaitGroup
		wait := func() { wg.Wait() }
		wg.Go(func() {})
		for {
			wait()
			wait = func() {}
			if testing.Short() {
				break
			}
		}
	})
}

// TestSavedWaitReplacedBeforeNextPassInCalledLiteral declares the saved
// literal and loops inside a literal called where it is written, after the
// Go; the first pass calls the literal that waits.
func TestSavedWaitReplacedBeforeNextPassInCalledLiteral(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	func() {
		wait := func() { wg.Wait() }
		for {
			wait()
			wait = func() {}
			if testing.Short() {
				break
			}
		}
	}()
}

// TestSavedWaitReplacedBeforeNextPassBesideOther follows a second variable,
// declared first, that is reassigned and holds a literal that may wait. Each
// variable keeps the literal it last held.
func TestSavedWaitReplacedBeforeNextPassBesideOther(t *testing.T) {
	var wg sync.WaitGroup
	other := func() { wg.Wait() }
	other = func() {}
	wait := func() { wg.Wait() }
	wg.Go(func() {})
	for {
		wait()
		wait = func() {}
		other()
		if testing.Short() {
			break
		}
	}
}

// TestSavedWaitReplacedBeforeNextPassFourth follows the waiting variable as
// the fourth reassigned variable with a literal that may wait, the last one
// followed path by path.
func TestSavedWaitReplacedBeforeNextPassFourth(t *testing.T) {
	var wg sync.WaitGroup
	first := func() { wg.Wait() }
	first = func() {}
	second := func() { wg.Wait() }
	second = func() {}
	third := func() { wg.Wait() }
	third = func() {}
	wait := func() { wg.Wait() }
	wg.Go(func() {})
	for {
		wait()
		wait = func() {}
		if testing.Short() {
			break
		}
	}
	first()
	second()
	third()
}

// TestSavedWaitReplacedInDeferredLiteralInLoop defers the replacement inside
// a loop. A deferred literal runs only as the test returns, after the call.
func TestSavedWaitReplacedInDeferredLiteralInLoop(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() { wg.Wait() }
	for range 2 {
		defer func() { wait = func() {} }()
	}
	wg.Go(func() {})
	wait()
}

// TestSavedWaitCalledFromNestedCalledLiterals calls the saved literal two
// literals down, each called where it is written, after the last assignment.
func TestSavedWaitCalledFromNestedCalledLiterals(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() {}
	wait = func() { wg.Wait() }
	wg.Go(func() {})
	func() {
		func() { wait() }()
	}()
}

// TestSavedWaitReplacedBeforeNextPassFifth replaces the waiting literal as the
// fifth reassigned variable in the function. The four before it hold no
// literal that waits, so they are not followed and leave room for it.
func TestSavedWaitReplacedBeforeNextPassFifth(t *testing.T) {
	var wg sync.WaitGroup
	first := func() {}
	first = func() {}
	second := func() {}
	second = func() {}
	third := func() {}
	third = func() {}
	fourth := func() {}
	fourth = func() {}
	wait := func() { wg.Wait() }
	wg.Go(func() {})
	for {
		wait()
		wait = func() {}
		if testing.Short() {
			break
		}
	}
	first()
	second()
	third()
	fourth()
}

// TestSavedWaitAssignedLastCalledInSubtest calls the saved literal from a
// subtest body that does not call t.Parallel, after the last assignment.
func TestSavedWaitAssignedLastCalledInSubtest(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() {}
	wait = func() { wg.Wait() }
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) { wait() })
}

// TestWaitBeforeInnerStartThenWaitAfter waits after the called literal that
// starts, which covers the start.
func TestWaitBeforeInnerStartThenWaitAfter(t *testing.T) {
	var wg sync.WaitGroup
	start := func() { wg.Go(func() {}) }
	func() {
		wg.Wait()
		start()
	}()
	wg.Wait()
}

// TestErrorBeforeSavedStartDropped returns its error before it calls start(),
// so the dropped error leaves nothing started.
func TestErrorBeforeSavedStartDropped(t *testing.T) {
	var wg sync.WaitGroup
	start := func() { wg.Go(func() {}) }
	_ = func() error {
		if testing.Short() {
			return errStop
		}
		start()
		wg.Wait()
		return nil
	}()
}

// TestStartBeforeParallelWaitedByTest starts before the subtest calls
// t.Parallel, so the Wait after t.Run follows the start.
func TestStartBeforeParallelWaitedByTest(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		wg.Go(func() {})
		t.Parallel()
	})
	wg.Wait()
}

// TestParallelSubtestWaitsAfterNestedSubtest waits in the parallel subtest
// after the plain subtest that starts.
func TestParallelSubtestWaitsAfterNestedSubtest(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		t.Parallel()
		var wg sync.WaitGroup
		t.Run("y", func(t *testing.T) {
			wg.Go(func() {})
		})
		wg.Wait()
	})
}

// TestParallelSubtestWaitsOwnGroupInsideParallel starts and waits inside a
// parallel subtest nested in another one.
func TestParallelSubtestWaitsOwnGroupInsideParallel(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		t.Parallel()
		t.Run("y", func(t *testing.T) {
			t.Parallel()
			var wg sync.WaitGroup
			wg.Go(func() {})
			wg.Wait()
		})
	})
}

// TestParallelSubtestInGroupWaitedAfterGroup starts in a parallel subtest of a
// plain subtest. t.Run("group") returns only after "x" finishes, so the Wait
// after it follows the start.
func TestParallelSubtestInGroupWaitedAfterGroup(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("group", func(t *testing.T) {
		t.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

// TestParallelOnNestedSubtestBeforeStart calls t.Parallel on a nested
// subtest's t, not on the t of the body that starts, so "x" runs before its
// t.Run returns.
func TestParallelOnNestedSubtestBeforeStart(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		t.Run("y", func(t *testing.T) { t.Parallel() })
		wg.Go(func() {})
	})
	wg.Wait()
}

// TestHelperParallelOnOtherSubtestBeforeStart calls a helper that makes a
// subtest of its own t parallel, which does not pause "x".
func TestHelperParallelOnOtherSubtestBeforeStart(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		runParallelCase(t)
		wg.Go(func() {})
	})
	wg.Wait()
}

// BenchmarkStartInRunWaitedAfter starts in a b.Run body, which runs before
// b.Run returns.
func BenchmarkStartInRunWaitedAfter(b *testing.B) {
	var wg sync.WaitGroup
	b.Run("x", func(b *testing.B) {
		wg.Go(func() {})
	})
	wg.Wait()
}

// TestTwoGroupsAroundParallelSubtest waits after two plain subtests around the
// parallel one; t.Run("group") returns after "x" finishes.
func TestTwoGroupsAroundParallelSubtest(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("outer", func(t *testing.T) {
		t.Run("group", func(t *testing.T) {
			t.Run("x", func(t *testing.T) {
				t.Parallel()
				wg.Go(func() {})
			})
		})
	})
	wg.Wait()
}

// TestParallelSubtestWaitsOnTestGroup waits in the parallel subtest on a group
// the test declares.
func TestParallelSubtestWaitsOnTestGroup(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		t.Parallel()
		wg.Go(func() {})
		wg.Wait()
	})
}

// TestSavedStartCalledBeforeParallel calls the saved start before t.Parallel.
func TestSavedStartCalledBeforeParallel(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		start := func() { wg.Go(func() {}) }
		start()
		t.Parallel()
	})
	wg.Wait()
}

// TestNestedSubtestStartsBeforeParallel starts in a plain subtest that runs
// before the outer subtest calls t.Parallel.
func TestNestedSubtestStartsBeforeParallel(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		t.Run("y", func(t *testing.T) { wg.Go(func() {}) })
		t.Parallel()
	})
	wg.Wait()
}

// TestParallelSubtestOnEmbeddingRunner runs "y" through a struct that embeds
// the t of "x", so t.Run("x") returns after "y" finishes.
func TestParallelSubtestOnEmbeddingRunner(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		runner := embedsTest{st}
		runner.Run("y", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

// TestParallelSubtestWaitsInCalledLiteral waits in a literal the parallel
// subtest calls in place.
func TestParallelSubtestWaitsInCalledLiteral(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		t.Parallel()
		wg.Go(func() {})
		func() { wg.Wait() }()
	})
}

// TestSavedParallelLiteralCalledWithT calls the literal with t, so it runs
// before the Wait, and its t.Parallel only pauses the test.
func TestSavedParallelLiteralCalledWithT(t *testing.T) {
	var wg sync.WaitGroup
	start := func(t *testing.T) {
		t.Parallel()
		wg.Go(func() {})
	}
	start(t)
	wg.Wait()
}

// TestSavedParallelLiteralCalledInSubtest calls the literal with the subtest's
// t and waits after it in the same subtest.
func TestSavedParallelLiteralCalledInSubtest(t *testing.T) {
	var wg sync.WaitGroup
	start := func(t *testing.T) {
		t.Parallel()
		wg.Go(func() {})
	}
	t.Run("a", func(t *testing.T) {
		start(t)
		wg.Wait()
	})
}

// TestParallelOnSliceElementInPlainLiteral calls Parallel on a slice element
// from a literal with no t of its own, which runs before the Wait.
func TestParallelOnSliceElementInPlainLiteral(t *testing.T) {
	var wg sync.WaitGroup
	tests := []*testing.T{t}
	start := func() {
		tests[0].Parallel()
		wg.Go(func() {})
	}
	start()
	wg.Wait()
}

// TestParallelSubtestOnIndexedRunner runs "y" on the t of "x" through a slice,
// and t.Run("x") returns only after "y" finishes. The check cannot tell which
// t the slice holds, so it reads t.Run("y") as finished when it returns.
func TestParallelSubtestOnIndexedRunner(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		runners := []*testing.T{st}
		runners[0].Run("y", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

// TestParallelOnReturningBranchBeforeStart calls t.Parallel only on a branch
// that returns before the start, so the start runs before t.Run("x") returns.
func TestParallelOnReturningBranchBeforeStart(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		if testing.Short() {
			t.Parallel()
			return
		}
		wg.Go(func() {})
	})
	wg.Wait()
}

// TestHandedParallelSubtestWaitedAfterPlainParent hands the body to runCase,
// which runs it on the t of "x". "x" never calls t.Parallel, so t.Run("x")
// returns after the subtest finishes.
func TestHandedParallelSubtestWaitedAfterPlainParent(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		runCase(st, func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

func callWith(t *testing.T, body func(*testing.T)) { body(t) }

// TestParallelLiteralHandedToCaller hands the literal to callWith, which calls
// it with the t of "x", so it runs before the Wait in "x".
func TestParallelLiteralHandedToCaller(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		callWith(st, func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
		wg.Wait()
	})
}

// TestSavedParallelBodyRunInGroup runs a body saved outside "group" on the t
// of "group", which never calls t.Parallel, so t.Run("group") returns after
// "x" finishes.
func TestSavedParallelBodyRunInGroup(t *testing.T) {
	var wg sync.WaitGroup
	body := func(t *testing.T) {
		t.Parallel()
		wg.Go(func() {})
	}
	t.Run("group", func(t *testing.T) { t.Run("x", body) })
	wg.Wait()
}

// TestParallelSubtestWaitedAfterRunAndInCleanup waits right after t.Run("x"),
// which returns before "x" starts, and again in t.Cleanup, which runs after
// "x" finishes.
func TestParallelSubtestWaitedAfterRunAndInCleanup(t *testing.T) {
	var wg sync.WaitGroup
	t.Cleanup(wg.Wait)
	t.Run("x", func(t *testing.T) {
		t.Parallel()
		wg.Go(func() {})
	})
	wg.Wait()
}

// TestGroupRunThroughHelperWaited hands "group" to runCase, which runs it
// with t.Run, and t.Run returns only after "x" finishes, so the Wait after
// runCase follows the Go. The check reads a group handed to a function as
// run before that call returns.
func TestGroupRunThroughHelperWaited(t *testing.T) {
	var wg sync.WaitGroup
	runCase(t, func(gt *testing.T) {
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

func each(t *testing.T, body func(*testing.T)) {
	t.Run("b", func(t *testing.T) { body(t) })
}

// TestGroupRunThroughWrapperWaited is TestGroupRunThroughHelperWaited with a
// helper that calls the group from inside its own t.Run body.
func TestGroupRunThroughWrapperWaited(t *testing.T) {
	var wg sync.WaitGroup
	each(t, func(gt *testing.T) {
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

// TestGroupRunThroughHelperInSubtestWaited is TestGroupRunThroughHelperWaited
// inside a subtest that never calls t.Parallel.
func TestGroupRunThroughHelperInSubtestWaited(t *testing.T) {
	t.Run("outer", func(ot *testing.T) {
		var wg sync.WaitGroup
		runCase(ot, func(gt *testing.T) {
			gt.Run("x", func(t *testing.T) {
				t.Parallel()
				wg.Go(func() {})
			})
		})
		wg.Wait()
	})
}

// TestSavedGroupRunThroughHelperWaited saves "group" in a local before handing
// it to runCase.
func TestSavedGroupRunThroughHelperWaited(t *testing.T) {
	var wg sync.WaitGroup
	group := func(gt *testing.T) {
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	}
	runCase(t, group)
	wg.Wait()
}

// TestParallelSubtestCleanupWaitsThroughHelper waits in t.Cleanup through
// waitAll, which runs after "x" finishes. The group's address is handed to a
// function, so the check reads "x" as run before t.Run("x") returns.
func TestParallelSubtestCleanupWaitsThroughHelper(t *testing.T) {
	var wg sync.WaitGroup
	t.Cleanup(func() { waitAll(&wg) })
	t.Run("x", func(t *testing.T) {
		t.Parallel()
		wg.Go(func() {})
	})
	wg.Wait()
}

// TestParallelSubtestCleanupWaitsThroughLocal waits in t.Cleanup through a
// local the check cannot follow into t.Cleanup.
func TestParallelSubtestCleanupWaitsThroughLocal(t *testing.T) {
	var wg sync.WaitGroup
	stop := func() { wg.Wait() }
	t.Cleanup(stop)
	t.Run("x", func(t *testing.T) {
		t.Parallel()
		wg.Go(func() {})
	})
	wg.Wait()
}

func registerWait(t *testing.T, wg *sync.WaitGroup) { t.Cleanup(wg.Wait) }

// TestParallelSubtestCleanupRegisteredByHelper has registerWait add the
// t.Cleanup that waits.
func TestParallelSubtestCleanupRegisteredByHelper(t *testing.T) {
	var wg sync.WaitGroup
	registerWait(t, &wg)
	t.Run("x", func(t *testing.T) {
		t.Parallel()
		wg.Go(func() {})
	})
	wg.Wait()
}

// TestGroupCleanupWaitsThroughHelper is
// TestParallelSubtestCleanupWaitsThroughHelper inside "group".
func TestGroupCleanupWaitsThroughHelper(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("group", func(gt *testing.T) {
		gt.Cleanup(func() { waitAll(&wg) })
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

// TestSavedGroupCalledInPlainGroup calls g with the t of "group", which never
// calls t.Parallel, so t.Run("group") returns after "x" finishes. The check
// cannot place the call of g, which sits in another literal than g, so it
// reads "x" as run before g returns.
func TestSavedGroupCalledInPlainGroup(t *testing.T) {
	var wg sync.WaitGroup
	g := func(gt *testing.T) {
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	}
	t.Run("group", func(t *testing.T) { g(t) })
	wg.Wait()
}

// TestDeclaredGroupCalledInPlainGroup is TestSavedGroupCalledInPlainGroup
// with var g.
func TestDeclaredGroupCalledInPlainGroup(t *testing.T) {
	var wg sync.WaitGroup
	var g = func(gt *testing.T) {
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	}
	t.Run("group", func(t *testing.T) { g(t) })
	wg.Wait()
}

// TestGroupCalledInPlaceInPlainGroup calls the literal where it is written,
// with the t of "group", so "x" is a subtest of "group".
func TestGroupCalledInPlaceInPlainGroup(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("group", func(t *testing.T) {
		func(gt *testing.T) {
			gt.Run("x", func(t *testing.T) {
				t.Parallel()
				wg.Go(func() {})
			})
		}(t)
	})
	wg.Wait()
}

// TestGroupParallelOnlyInUncalledLiteral never runs the literal that calls
// gt.Parallel, so "group" is not parallel and t.Run("group") returns after
// "x" finishes.
func TestGroupParallelOnlyInUncalledLiteral(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("group", func(gt *testing.T) {
		_ = func() { gt.Parallel() }
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

// TestGroupCalledWithAliasOfGroupT runs "x" on tt, which is the t of "group",
// so t.Run("group") returns after "x" finishes. The check does not follow tt to
// the t of "group", so it reads "x" as run before g returns.
func TestGroupCalledWithAliasOfGroupT(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("group", func(t *testing.T) {
		tt := t
		g := func(gt *testing.T) {
			gt.Run("x", func(t *testing.T) {
				t.Parallel()
				wg.Go(func() {})
			})
		}
		g(tt)
	})
	wg.Wait()
}

// TestGroupCalledWithTSecond passes the t of "group" as the second argument.
func TestGroupCalledWithTSecond(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("group", func(t *testing.T) {
		g := func(name string, gt *testing.T) {
			gt.Run(name, func(t *testing.T) {
				t.Parallel()
				wg.Go(func() {})
			})
		}
		g("x", t)
	})
	wg.Wait()
}

type embeddedRunner struct{ *testing.T }

// TestGroupCalledWithEmbeddedT passes the t of "group" through an embedded
// field.
func TestGroupCalledWithEmbeddedT(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("group", func(t *testing.T) {
		r := embeddedRunner{T: t}
		g := func(gt *testing.T) {
			gt.Run("x", func(t *testing.T) {
				t.Parallel()
				wg.Go(func() {})
			})
		}
		g(r.T)
	})
	wg.Wait()
}

type fieldRunner struct{ t *testing.T }

// TestParallelSubtestOnFieldOfGroupT runs "x" on a struct field holding the t
// of "group".
func TestParallelSubtestOnFieldOfGroupT(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("group", func(gt *testing.T) {
		s := fieldRunner{t: gt}
		s.t.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

// TestParallelSubtestOnReassignedT runs "x" on r, reassigned to the t of
// "group".
func TestParallelSubtestOnReassignedT(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("group", func(gt *testing.T) {
		r := t
		r = gt
		r.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

// TestGroupCalledInPlaceWithAlias calls the literal where it is written with
// an alias of the t of "group".
func TestGroupCalledInPlaceWithAlias(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("group", func(t *testing.T) {
		alias := t
		func(x *testing.T) {
			x.Run("x", func(t *testing.T) {
				t.Parallel()
				wg.Go(func() {})
			})
		}(alias)
	})
	wg.Wait()
}

// TestParallelSubtestOnOuterVarAssignedTwice runs "x" on cur, which holds the
// t of "group" when t.Run("x") runs. The check does not follow a variable
// assigned more than once, so it reads "x" as run before t.Run("x") returns.
func TestParallelSubtestOnOuterVarAssignedTwice(t *testing.T) {
	var wg sync.WaitGroup
	var cur *testing.T
	cur = t
	t.Run("group", func(gt *testing.T) {
		cur = gt
		cur.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

var packageT *testing.T

// TestParallelSubtestOnPackageT runs "x" on a package-level variable holding
// the t of "group".
func TestParallelSubtestOnPackageT(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("group", func(gt *testing.T) {
		packageT = gt
		packageT.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

// TestGroupCalledWithPackageT calls g with a package-level variable holding
// the t of "group".
func TestGroupCalledWithPackageT(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("group", func(gt *testing.T) {
		packageT = gt
		g := func(rt *testing.T) {
			rt.Run("x", func(t *testing.T) {
				t.Parallel()
				wg.Go(func() {})
			})
		}
		g(packageT)
	})
	wg.Wait()
}

// TestGroupCalledWithOuterVarAssignedTwice calls g with cur, which holds the t
// of "group" when g runs.
func TestGroupCalledWithOuterVarAssignedTwice(t *testing.T) {
	var wg sync.WaitGroup
	var cur *testing.T
	cur = t
	t.Run("group", func(gt *testing.T) {
		cur = gt
		g := func(rt *testing.T) {
			rt.Run("x", func(t *testing.T) {
				t.Parallel()
				wg.Go(func() {})
			})
		}
		g(cur)
	})
	wg.Wait()
}

// TestParallelSubtestOnSiblingParamThroughOuterLocal runs "x" on cur, which
// setup sets to the t of "group", so t.Run("group") returns after "x".
func TestParallelSubtestOnSiblingParamThroughOuterLocal(t *testing.T) {
	var wg sync.WaitGroup
	var cur *testing.T
	setup := func(st *testing.T) { cur = st }
	t.Run("group", func(gt *testing.T) {
		setup(gt)
		cur.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

// TestGroupCalledWithSiblingParamThroughOuterLocal calls g with cur, which
// setup sets to the t of "group".
func TestGroupCalledWithSiblingParamThroughOuterLocal(t *testing.T) {
	var wg sync.WaitGroup
	var cur *testing.T
	setup := func(st *testing.T) { cur = st }
	t.Run("group", func(gt *testing.T) {
		setup(gt)
		g := func(rt *testing.T) {
			rt.Run("x", func(t *testing.T) {
				t.Parallel()
				wg.Go(func() {})
			})
		}
		g(cur)
	})
	wg.Wait()
}

// TestParallelSubtestOnSiblingParamThroughInnerLocal runs "x" on cur, which
// setup sets through its own local to the t of "group".
func TestParallelSubtestOnSiblingParamThroughInnerLocal(t *testing.T) {
	var wg sync.WaitGroup
	var cur *testing.T
	setup := func(st *testing.T) {
		inner := st
		cur = inner
	}
	t.Run("group", func(gt *testing.T) {
		setup(gt)
		cur.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

// TestParallelSubtestOnParamWrittenThroughPointer runs "x" on t after *p sets
// it to the t of "group".
func TestParallelSubtestOnParamWrittenThroughPointer(t *testing.T) {
	var wg sync.WaitGroup
	p := &t
	t.Run("group", func(gt *testing.T) {
		*p = gt
		t.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

// TestGroupCalledWithParamWrittenThroughPointer calls g with t after *p sets
// it to the t of "group".
func TestGroupCalledWithParamWrittenThroughPointer(t *testing.T) {
	var wg sync.WaitGroup
	p := &t
	t.Run("group", func(gt *testing.T) {
		*p = gt
		g := func(rt *testing.T) {
			rt.Run("x", func(t *testing.T) {
				t.Parallel()
				wg.Go(func() {})
			})
		}
		g(t)
	})
	wg.Wait()
}
