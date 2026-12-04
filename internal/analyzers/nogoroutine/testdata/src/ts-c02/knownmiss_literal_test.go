// Documented TS-C02 coverage gaps in function literals: the literal holding
// the Go runs after the Wait or alongside it, a t.Fatal skips the Wait, or a
// function around the literal returns only a non-nil error, which excuses the
// literal's own unwaited success path, a subtest reaches t.Parallel in a way
// the check does not see, a called literal's error is dropped in a way the
// check reads as handling it, a deferred call's argument waits before the
// start, a loop's later pass reaches a start written before t.Parallel, a
// literal held by a local calls t.Parallel before the start, a parallel body
// is handed to a function that runs it with t.Run, a parallel literal is
// handed to a function that calls it with a subtest's t, a t.Parallel sits
// inside a branch, a group or a literal holding a parallel
// subtest escapes the uses the check follows, a group is declared at package
// level or wrapped in a type, a fuzz target calls a saved parallel body, a
// Go sits in a literal that is not an in-place t.Run body, t.Run is called on
// an alias, an embedding struct or an outer t, or
// a group in a
// struct field is waited by an exported method that runs before a parallel
// subtest resumes.
package fixture

import (
	"context"
	"fmt"
	"subtesthelp"
	"sync"
	"testing"

	"golang.org/x/sync/errgroup"
)

// TestSavedLiteralCalledAfterWaitAndHanded leaks the goroutine.
//
// known-miss: the local is also handed to another call, so the check does not
// follow it to its calls and reads the start where the literal is written,
// before the Wait (ENG-809).
func TestSavedLiteralCalledAfterWaitAndHanded(t *testing.T) {
	var wg sync.WaitGroup
	run := func() { wg.Go(func() {}) }
	wg.Wait()
	run()
	ignore(run)
}

// TestSavedLiteralCopiedThenCalledAfterWait leaks the goroutine.
//
// known-miss: the local is copied to another local, so the check reads the
// start where the literal is written, before the Wait (ENG-809).
func TestSavedLiteralCopiedThenCalledAfterWait(t *testing.T) {
	var wg sync.WaitGroup
	run := func() { wg.Go(func() {}) }
	again := run
	wg.Wait()
	again()
}

// TestDeclaredLiteralAssignedThenCalledAfterWait leaks the goroutine.
//
// known-miss: the local is declared before the literal is assigned to it, so
// the check reads the start where the literal is written, before the Wait
// (ENG-809).
func TestDeclaredLiteralAssignedThenCalledAfterWait(t *testing.T) {
	var wg sync.WaitGroup
	var run func()
	run = func() { wg.Go(func() {}) }
	wg.Wait()
	run()
}

// TestSavedTryGoCalledAfterWait leaks the goroutine.
//
// known-miss: a TryGo in a saved literal is read where the literal is written,
// before the Wait (ENG-809).
func TestSavedTryGoCalledAfterWait(t *testing.T) {
	var g errgroup.Group
	run := func() { g.TryGo(func() error { return nil }) }
	_ = g.Wait()
	run()
}

// TestGoInCleanup leaks the goroutine.
//
// known-miss: t.Cleanup runs its literal after the test body, so the Go starts
// after the Wait (ENG-809).
func TestGoInCleanup(t *testing.T) {
	var wg sync.WaitGroup
	t.Cleanup(func() { wg.Go(func() {}) })
	wg.Wait()
}

// TestDeferredGoInSubtest leaks the goroutine.
//
// known-miss: the deferred literal runs when the subtest returns, so the Go
// starts after the Wait (ENG-809).
func TestDeferredGoInSubtest(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var wg sync.WaitGroup
		defer func() { wg.Go(func() {}) }()
		wg.Wait()
	})
}

// TestGoInOtherGroupInSubtest leaks the goroutine.
//
// known-miss: the Go runs in a goroutine of another group, so the Wait can run
// before it (ENG-809).
func TestGoInOtherGroupInSubtest(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var wg, other sync.WaitGroup
		other.Go(func() { wg.Go(func() {}) })
		wg.Wait()
		other.Wait()
	})
}

// TestFatalBeforeWaitInSubtest leaks the goroutine.
//
// known-miss: t.Fatal ends the subtest's goroutine, so the Wait after it never
// runs (ENG-810).
func TestFatalBeforeWaitInSubtest(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var wg sync.WaitGroup
		wg.Go(func() {})
		if testing.Short() {
			t.Fatal("short")
		}
		wg.Wait()
	})
}

// namedErrorShadowed leaks the goroutine when the literal returns its own unset
// error before the Wait.
//
// known-miss: the function around the literal returns only its set error, so
// its failure path excuses the start inside the literal (ENG-805).
func namedErrorShadowed() (err error) {
	err = errStop
	run := func() (err error) {
		var wg sync.WaitGroup
		wg.Go(func() {})
		if testing.Short() {
			return err
		}
		wg.Wait()
		return nil
	}
	_ = run()
	return err
}

// literalNoWaitInFailingFunc leaks the goroutine: the literal reaches no Wait.
//
// known-miss: the function around the literal returns only a non-nil error, so
// its failure path excuses the start inside the literal (ENG-805).
func literalNoWaitInFailingFunc() error {
	run := func() {
		var wg sync.WaitGroup
		wg.Go(func() {})
	}
	run()
	return errStop
}

// TestParallelThroughCalledLiteralParam leaks the goroutine: the subtest is
// parallel, so its Wait runs after the test function returns.
//
// known-miss: t.Parallel runs on a literal's own parameter that the subtest's
// t is handed to, and the check follows only declared functions.
func TestParallelThroughCalledLiteralParam(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		func(inner *testing.T) { inner.Parallel() }(t)
		wg.Wait()
	})
}

// TestParallelThroughMethodValue leaks the goroutine the same way.
//
// known-miss: t.Parallel runs through a method value, which names no call
// on t.
func TestParallelThroughMethodValue(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		parallel := t.Parallel
		parallel()
		wg.Wait()
	})
}

// TestParallelThroughInterface leaks the goroutine the same way.
//
// known-miss: t.Parallel runs through an interface method, which resolves to
// no testing.T method.
func TestParallelThroughInterface(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		var marker interface{ Parallel() } = t
		marker.Parallel()
		wg.Wait()
	})
}

type subtestHolderField struct {
	t *testing.T
}

// TestParallelThroughField leaks the goroutine the same way.
//
// known-miss: t.Parallel runs on a struct field holding the subtest's t, and
// the check does not follow what a field holds.
func TestParallelThroughField(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		holder := subtestHolderField{t: t}
		holder.t.Parallel()
		wg.Wait()
	})
}

func markParallelTB(tb testing.TB) { tb.(*testing.T).Parallel() }

// TestParallelThroughTB leaks the goroutine the same way.
//
// known-miss: the helper takes testing.TB and asserts it back to *testing.T,
// so the call is not on the parameter it was handed.
func TestParallelThroughTB(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		markParallelTB(t)
		wg.Wait()
	})
}

// TestSkipBeforeWaitInSubtest leaks the goroutine when the subtest skips.
//
// known-miss: t.Skip ends the subtest, so the Wait after it never runs, but
// the check treats t.Skip as returning (ENG-810).
func TestSkipBeforeWaitInSubtest(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		if testing.Short() {
			t.Skip("short")
		}
		wg.Wait()
	})
}

// TestParallelThroughOtherPackage leaks the goroutine: the subtest is
// parallel, so its Wait runs after the test function returns.
//
// known-miss: t.Parallel runs in a helper in another package, and the check
// follows only functions declared in the package it checks.
func TestParallelThroughOtherPackage(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		subtesthelp.Parallel(t)
		wg.Wait()
	})
}

// TestParallelThroughEmbeddingSetLater leaks the goroutine: the subtest is
// parallel, so its Wait runs after the test function returns.
//
// known-miss: the embedded t is set by a field assignment, and the check only
// reads the struct literal that built the value.
func TestParallelThroughEmbeddingSetLater(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		var suite embeddedSubtest
		suite.T = t
		suite.Parallel()
		wg.Wait()
	})
}

// TestParallelThroughOtherPackageAboveParallelSubtest leaks the goroutine:
// "x" is parallel, so "y" and its Wait run after the test function returns.
//
// known-miss: t.Parallel runs in a helper in another package, so "x" counts
// as a plain subtest and a parallel subtest on its t counts as waited.
func TestParallelThroughOtherPackageAboveParallelSubtest(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	t.Run("x", func(t *testing.T) {
		subtesthelp.Parallel(t)
		t.Run("y", func(t *testing.T) {
			t.Parallel()
			wg.Wait()
		})
	})
}

func swallow(error) error {
	return nil
}

func clearError(err *error) {
	*err = nil
}

// literalErrorSwallowed leaks the goroutine.
//
// known-miss: the returned call mentions the error, so it is read as
// returning a non-nil error, but swallow returns nil (ENG-1002).
func literalErrorSwallowed() error {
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
		return swallow(err)
	}
	return nil
}

// literalErrorClearedThroughPointer leaks the goroutine.
//
// known-miss: clearError sets the error to nil through a pointer,
// which the check does not see, so the nil branch counts as waited (ENG-1002).
func literalErrorClearedThroughPointer() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
	clearError(&err)
	if err == nil {
		return nil
	}
	return err
}

// literalErrorClearedInClosure leaks the goroutine.
//
// known-miss: the closure sets the error to nil, which the check does
// not see, so the wrapped return counts as returning a non-nil error (ENG-1002).
func literalErrorClearedInClosure() error {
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
		func() { err = nil }()
		return fmt.Errorf("%w", err)
	}
	return nil
}

func parseResult(error) (int, error) {
	return 0, nil
}

// literalCallSwallowed leaks the goroutine.
//
// known-miss: the returned call holds the literal's call, so it is read
// as handing the error up, but swallow returns nil (ENG-1002).
func literalCallSwallowed() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	return swallow(func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}())
}

// literalErrorSwallowedUnchecked leaks the goroutine.
//
// known-miss: the returned call mentions the error, so it is read as
// handing the error up, but swallow returns nil (ENG-1002).
func literalErrorSwallowedUnchecked() error {
	var wg sync.WaitGroup
	wg.Go(func() {})
	err := func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}()
	return swallow(err)
}

// literalErrorParsed leaks the goroutine.
//
// known-miss: err is bound to parseResult's error, which drops the
// literal's error, so the nil branch counts as waited (ENG-1002).
func literalErrorParsed() (int, error) {
	var wg sync.WaitGroup
	wg.Go(func() {})
	v, err := parseResult(func() error {
		if testing.Short() {
			return context.Canceled
		}
		wg.Wait()
		return nil
	}())
	if err != nil {
		return 0, err
	}
	return v, nil
}

func keep(bool) {}

// TestDeferArgWaitsBeforeStart leaks the goroutine.
//
// known-miss: a deferred call's argument runs at the defer statement, before
// the start, but the check counts every Wait under a defer as running last
// (ENG-1000).
func TestDeferArgWaitsBeforeStart(t *testing.T) {
	var wg sync.WaitGroup
	defer keep(func() bool { wg.Wait(); return true }())
	wg.Go(work)
}

// TestDeferArgFatalThenWait leaks the goroutine.
//
// known-miss: the same deferred argument, with a t.Fatal that falls through
// to the Wait (ENG-1000).
func TestDeferArgFatalThenWait(t *testing.T) {
	var wg sync.WaitGroup
	defer keep(func() bool {
		if testing.Short() {
			t.Fatal("short")
		}
		wg.Wait()
		return true
	}())
	wg.Go(work)
}

// TestLoopStartBeforeParallel leaks the goroutine the second pass starts.
//
// known-miss: the Go is written before t.Parallel and is read where it is
// written, but the loop's second pass reaches it after the first pass called
// t.Parallel, so it starts after the test's Wait.
func TestLoopStartBeforeParallel(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		for i := range 2 {
			wg.Go(func() {})
			if i == 0 {
				t.Parallel()
			}
		}
	})
	wg.Wait()
}

type parallelSubtestPool struct{ wg sync.WaitGroup }

// Close waits on the pool's group.
func (p *parallelSubtestPool) Close() { p.wg.Wait() }

// TestFieldGroupParallelSubtest leaks the goroutine: Close runs before the
// parallel subtest resumes.
//
// known-miss: the group is a struct field, so an exported method that waits
// on it is enough, wherever it is called.
func TestFieldGroupParallelSubtest(t *testing.T) {
	var p parallelSubtestPool
	t.Run("x", func(t *testing.T) {
		t.Parallel()
		p.wg.Go(func() {})
	})
	p.Close()
}

// TestParallelThroughOtherPackageStarts leaks the goroutine: the subtest is
// parallel, so its Go starts after the test's Wait.
//
// known-miss: t.Parallel runs in a helper in another package, and the check
// follows only functions declared in the package it checks.
func TestParallelThroughOtherPackageStarts(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		subtesthelp.Parallel(t)
		wg.Go(func() {})
	})
	wg.Wait()
}

// TestParallelInSavedLiteralBeforeStart leaks: the literal held by mark calls
// t.Parallel before the start, so "x" resumes after the Wait, but the check
// reads only a t.Parallel in a literal called where it is written.
func TestParallelInSavedLiteralBeforeStart(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		mark := func() { t.Parallel() }
		mark()
		wg.Go(func() {})
	})
	wg.Wait()
}

// TestParallelSubtestHandedToRunnerStarts leaks: runCase runs the body as a
// parallel subtest of "x", which resumes only after the body of "x" returns,
// after its Wait.
//
// known-miss: the check does not follow runCase to its t.Run, so it reads the
// body as called before the Wait.
func TestParallelSubtestHandedToRunnerStarts(t *testing.T) {
	t.Run("x", func(st *testing.T) {
		var wg sync.WaitGroup
		runCase(st, func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
		wg.Wait()
	})
}

// TestParallelSubtestRunThroughSliceStarts leaks: "x" runs on the test's own t
// and calls t.Parallel, so it starts after the Wait.
//
// known-miss: the check cannot tell which t the slice holds, so it reads the
// body as run before t.Run returns.
func TestParallelSubtestRunThroughSliceStarts(t *testing.T) {
	var wg sync.WaitGroup
	runners := []*testing.T{t}
	runners[0].Run("x", func(t *testing.T) {
		t.Parallel()
		wg.Go(func() {})
	})
	wg.Wait()
}

// TestParallelLiteralHandedToCallerWaitedAfterParent leaks: callWith calls
// the literal with the t of "x", so "x" turns parallel and resumes after
// the test's body, after the Wait.
//
// known-miss: the check cannot show what callWith does with the literal, so
// it reads the literal as run before t.Run("x") returns.
func TestParallelLiteralHandedToCallerWaitedAfterParent(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		callWith(st, func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

// TestParallelOnReturningBranch leaks: the branch calls t.Parallel, starts
// the Go and returns, so "x" resumes after the Wait.
//
// known-miss: the check counts only a t.Parallel that runs on every path to
// the start, so it reads "x" as run before t.Run("x") returns.
func TestParallelOnReturningBranch(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		if !testing.Short() {
			t.Parallel()
			wg.Go(func() {})
			return
		}
	})
	wg.Wait()
}

// TestParallelOnBranchThenDeadReturn leaks: the return after t.Parallel
// never runs.
//
// known-miss: the check does not know the branch is dead, so it reads the
// t.Parallel the same as in TestParallelOnReturningBranch.
func TestParallelOnBranchThenDeadReturn(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		if !testing.Short() {
			t.Parallel()
			if false {
				return
			}
			wg.Go(func() {})
		}
	})
	wg.Wait()
}

// TestParallelSubtestCleanupWaitsInSibling leaks: the t.Cleanup is registered
// on sibling "y", which ends before "x" resumes, so its Wait runs first.
//
// known-miss: the group is handed to t.Cleanup as a method value, so the check
// cannot place that Wait and reads "x" as run before t.Run("x") returns.
func TestParallelSubtestCleanupWaitsInSibling(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		t.Parallel()
		wg.Go(func() {})
	})
	t.Run("y", func(t *testing.T) {
		t.Cleanup(wg.Wait)
	})
	wg.Wait()
}

// TestParallelSubtestGroupAddressTaken leaks: the Wait after t.Run("x") runs
// before "x" resumes, and nothing else waits.
//
// known-miss: the group's address is taken, and the check cannot tell a bare
// &wg from one handed to a helper that waits later, so it reads "x" as run
// before t.Run("x") returns.
func TestParallelSubtestGroupAddressTaken(t *testing.T) {
	var wg sync.WaitGroup
	t.Cleanup(func() { _ = &wg })
	t.Run("x", func(t *testing.T) {
		t.Parallel()
		wg.Go(func() {})
	})
	wg.Wait()
}

func forEachBackend(t *testing.T, body func(*testing.T)) {
	t.Run("backend", func(t *testing.T) {
		t.Parallel()
		body(t)
	})
}

// TestBodyRunInParallelWrapper leaks: forEachBackend runs the body inside a
// parallel subtest, which resumes after the Wait.
//
// known-miss: the check does not follow the body into forEachBackend.
func TestBodyRunInParallelWrapper(t *testing.T) {
	var wg sync.WaitGroup
	forEachBackend(t, func(t *testing.T) {
		wg.Go(func() {})
	})
	wg.Wait()
}

// TestHandedGroupItselfParallel leaks: "group" calls t.Parallel, so it
// resumes after the Wait, and "x" with it.
//
// known-miss: the group is handed to runCase, which the check does not
// follow, so it reads the group as run before runCase returns.
func TestHandedGroupItselfParallel(t *testing.T) {
	var wg sync.WaitGroup
	runCase(t, func(gt *testing.T) {
		gt.Parallel()
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

// TestSavedGroupCalledAndHanded leaks: g(t) runs "x" on the test's t, so "x"
// resumes after the Wait.
//
// known-miss: g is also handed to runCase, so the check cannot place every
// call of g and reads "x" as run before g returns.
func TestSavedGroupCalledAndHanded(t *testing.T) {
	var wg sync.WaitGroup
	g := func(gt *testing.T) {
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	}
	g(t)
	runCase(t, g)
	wg.Wait()
}

// TestSavedGroupAssignedTwice leaks the same way as
// TestSavedGroupCalledAndHanded.
//
// known-miss: g is assigned twice, which the check does not follow.
func TestSavedGroupAssignedTwice(t *testing.T) {
	var wg sync.WaitGroup
	g := func(*testing.T) {}
	g = func(gt *testing.T) {
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	}
	g(t)
	wg.Wait()
}

// TestSavedGroupInSlice leaks the same way, through a slice element.
//
// known-miss: the check does not follow a literal stored in a slice.
func TestSavedGroupInSlice(t *testing.T) {
	var wg sync.WaitGroup
	groups := []func(*testing.T){func(gt *testing.T) {
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	}}
	groups[0](t)
	wg.Wait()
}

// TestSavedGroupInStruct leaks the same way, through a struct field.
//
// known-miss: the check does not follow a literal stored in a field.
func TestSavedGroupInStruct(t *testing.T) {
	var wg sync.WaitGroup
	holder := struct{ run func(*testing.T) }{run: func(gt *testing.T) {
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	}}
	holder.run(t)
	wg.Wait()
}

// TestSavedGroupReturned leaks the same way, through a literal a literal
// returns.
//
// known-miss: the check does not follow a returned literal.
func TestSavedGroupReturned(t *testing.T) {
	var wg sync.WaitGroup
	make := func() func(*testing.T) {
		return func(gt *testing.T) {
			gt.Run("x", func(t *testing.T) {
				t.Parallel()
				wg.Go(func() {})
			})
		}
	}
	make()(t)
	wg.Wait()
}

// TestSavedGroupSentOnChannel leaks the same way, through a channel.
//
// known-miss: the check does not follow a literal sent on a channel.
func TestSavedGroupSentOnChannel(t *testing.T) {
	var wg sync.WaitGroup
	groups := make(chan func(*testing.T), 1)
	groups <- func(gt *testing.T) {
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	}
	(<-groups)(t)
	wg.Wait()
}

// TestSavedGroupAddressTaken leaks the same way.
//
// known-miss: the address of g is taken, so the check cannot place every call
// of g.
func TestSavedGroupAddressTaken(t *testing.T) {
	var wg sync.WaitGroup
	g := func(gt *testing.T) {
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	}
	run := &g
	(*run)(t)
	wg.Wait()
}

// TestParallelSubtestOnOneBranchStarts leaks on the branch that calls
// t.Parallel.
//
// known-miss: the check counts only a t.Parallel that runs on every path to
// the start, so it reads "x" as run before t.Run("x") returns.
func TestParallelSubtestOnOneBranchStarts(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		if testing.Short() {
			t.Parallel()
		}
		wg.Go(func() {})
	})
	wg.Wait()
}

// TestGroupParallelOnFalseBranch does not leak today, and leaks once the
// branch runs.
//
// known-miss: the same as TestParallelSubtestOnOneBranchStarts, for the
// group around a parallel subtest.
func TestGroupParallelOnFalseBranch(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("group", func(gt *testing.T) {
		if testing.Short() {
			gt.Parallel()
		}
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

var packageGroup sync.WaitGroup

// TestPackageGroupParallelSubtest leaks: "x" resumes after the Wait.
//
// known-miss: a package-level group may be waited anywhere, so the check
// reads "x" as run before t.Run("x") returns.
func TestPackageGroupParallelSubtest(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		t.Parallel()
		packageGroup.Go(func() {})
	})
	packageGroup.Wait()
}

type wrappedGroup struct{ sync.WaitGroup }

// TestWrappedGroupParallelSubtest leaks: "x" resumes after the Wait.
//
// known-miss: the group is a field of a type with its own Wait, so the check
// reads "x" as run before t.Run("x") returns.
func TestWrappedGroupParallelSubtest(t *testing.T) {
	var group wrappedGroup
	t.Run("x", func(t *testing.T) {
		t.Parallel()
		group.Go(func() {})
	})
	group.Wait()
}

// TestSavedGroupDeferred leaks: the deferred g(t) starts "x" after the Wait.
//
// known-miss: g is called in a defer, which the check does not place.
func TestSavedGroupDeferred(t *testing.T) {
	var wg sync.WaitGroup
	g := func(gt *testing.T) {
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	}
	defer g(t)
	wg.Wait()
}

// TestSavedGroupCalledFromTwoFunctions leaks: g(t) runs "x" on the test's t,
// so "x" resumes after the Wait.
//
// known-miss: g is also called inside "y", so the check cannot place every
// call of g in one function.
func TestSavedGroupCalledFromTwoFunctions(t *testing.T) {
	var wg sync.WaitGroup
	g := func(gt *testing.T) {
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	}
	g(t)
	t.Run("y", func(yt *testing.T) { g(yt) })
	wg.Wait()
}

// TestParallelInLoopThenBreak leaks: the loop calls t.Parallel once, so "x"
// resumes after the Wait.
//
// known-miss: the check counts a t.Parallel only outside any loop.
func TestParallelInLoopThenBreak(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		for {
			t.Parallel()
			break
		}
		wg.Go(func() {})
	})
	wg.Wait()
}

// TestGroupHandedToPlainHelper leaks: callWith calls the group with the
// test's t, so "x" resumes after the Wait.
//
// known-miss: the check does not follow the group into callWith.
func TestGroupHandedToPlainHelper(t *testing.T) {
	var wg sync.WaitGroup
	callWith(t, func(gt *testing.T) {
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}

// FuzzSavedBodyParallel leaks: each seed's body calls t.Parallel, so its Go
// runs after f.Fuzz returns and after the Wait.
//
// known-miss: the check does not count a t.Parallel in a saved body that the
// fuzz target calls.
func FuzzSavedBodyParallel(f *testing.F) {
	var wg sync.WaitGroup
	f.Add("seed")
	body := func(t *testing.T) {
		t.Parallel()
		wg.Go(func() {})
	}
	f.Fuzz(func(t *testing.T, s string) {
		body(t)
	})
	wg.Wait()
}

// TestSavedParallelSubtestStarts leaks the same way through a saved body.
//
// known-miss: the check reads a paused start only through t.Run bodies written
// in place on the t of the function around them, and here the body is run through a local, not written in place in t.Run.
func TestSavedParallelSubtestStarts(t *testing.T) {
	var wg sync.WaitGroup
	body := func(t *testing.T) {
		t.Parallel()
		wg.Go(func() {})
	}
	t.Run("x", body)
	wg.Wait()
}

// TestParallelSubtestStartsInCalledLiteral leaks: the literal called in place
// runs after t.Parallel, still after the test's Wait.
//
// known-miss: the check reads a paused start only through t.Run bodies written
// in place on the t of the function around them, and here the start sits in a literal that is not a t.Run body.
func TestParallelSubtestStartsInCalledLiteral(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		t.Parallel()
		func() {
			wg.Go(func() {})
		}()
	})
	wg.Wait()
}

// TestSavedLiteralBeforeParallelCalledAfter leaks: the literal is written
// before t.Parallel but called after it.
//
// known-miss: the check reads a paused start only through t.Run bodies written
// in place on the t of the function around them, and here the start sits in a saved literal, not a t.Run body.
func TestSavedLiteralBeforeParallelCalledAfter(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		start := func() {
			wg.Go(func() {})
		}
		t.Parallel()
		start()
	})
	wg.Wait()
}

// TestParallelSubtestThroughHelperLiteralStarts leaks: the helper literal runs
// "y" on the t of "x", so "y" resumes after the body of "x" returns.
//
// known-miss: the check reads a paused start only through t.Run bodies written
// in place on the t of the function around them, and here the subtest is run by a literal called through a local.
func TestParallelSubtestThroughHelperLiteralStarts(t *testing.T) {
	t.Run("x", func(st *testing.T) {
		var wg sync.WaitGroup
		helper := func(st2 *testing.T) {
			st2.Run("y", func(t *testing.T) {
				t.Parallel()
				wg.Go(func() {})
			})
		}
		helper(st)
		wg.Wait()
	})
}

// TestDeferredStartBeforeParallel leaks: the deferred start runs when "y"
// ends, after t.Parallel.
//
// known-miss: the check reads a paused start only through t.Run bodies written
// in place on the t of the function around them, and here the start sits in a deferred literal, not a t.Run body.
func TestDeferredStartBeforeParallel(t *testing.T) {
	t.Run("x", func(st *testing.T) {
		var wg sync.WaitGroup
		st.Run("y", func(t *testing.T) {
			defer func() {
				wg.Go(func() {})
			}()
			t.Parallel()
		})
		wg.Wait()
	})
}

// TestParallelInCalledLiteralBeforeStart leaks: the literal called in place
// calls t.Parallel before it starts.
//
// known-miss: the check reads a paused start only through t.Run bodies written
// in place on the t of the function around them, and here the start sits in a literal that is not a t.Run body.
func TestParallelInCalledLiteralBeforeStart(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		func() {
			t.Parallel()
			wg.Go(func() {})
		}()
	})
	wg.Wait()
}

// TestGroupRunThroughHelperWaitsInside leaks: "x" is parallel, so it starts
// after the body of "group" returns, after the Wait inside "group".
//
// known-miss: the check reads a paused start only through t.Run bodies written
// in place on the t of the function around them, and here the group literal is handed to a helper, not written in place in t.Run.
func TestGroupRunThroughHelperWaitsInside(t *testing.T) {
	runCase(t, func(gt *testing.T) {
		var wg sync.WaitGroup
		gt.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
		wg.Wait()
	})
}

// TestSavedGroupCalledInPlaceLeaks leaks: "group" is a local only ever
// called, so it returns before "x" starts, and the Wait after it runs first.
//
// known-miss: the check reads a paused start only through t.Run bodies written
// in place on the t of the function around them, and here the group is a literal called through a local.
func TestSavedGroupCalledInPlaceLeaks(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("outer", func(ot *testing.T) {
		group := func(gt *testing.T) {
			gt.Run("x", func(t *testing.T) {
				t.Parallel()
				wg.Go(func() {})
			})
			wg.Wait()
		}
		group(ot)
	})
}

// TestAliasRunnerParallelSubtest leaks: "x" runs on the test's t through tt,
// so it resumes after the Wait.
//
// known-miss: t.Run is called on tt, not on the t parameter itself.
func TestAliasRunnerParallelSubtest(t *testing.T) {
	var wg sync.WaitGroup
	tt := t
	tt.Run("x", func(t *testing.T) {
		t.Parallel()
		wg.Go(func() {})
	})
	wg.Wait()
}

// TestEmbeddedRunnerParallelSubtest leaks: "x" runs on the test's t through
// an embedded field, so it resumes after the Wait.
//
// known-miss: t.Run is called on a struct embedding t, not on the t
// parameter itself.
func TestEmbeddedRunnerParallelSubtest(t *testing.T) {
	var wg sync.WaitGroup
	r := embeddedRunner{T: t}
	r.Run("x", func(t *testing.T) {
		t.Parallel()
		wg.Go(func() {})
	})
	wg.Wait()
}

// TestParallelSubtestOnOuterTInsideGroup leaks: "x" runs on the test's t, not
// on the t of "group", so it resumes after the test's body returns.
//
// known-miss: t.Run is called on a t from outside the literal around it.
func TestParallelSubtestOnOuterTInsideGroup(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("group", func(gt *testing.T) {
		t.Run("x", func(t *testing.T) {
			t.Parallel()
			wg.Go(func() {})
		})
	})
	wg.Wait()
}
