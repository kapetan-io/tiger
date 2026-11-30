// Paths that end in t.Fatal, t.Fatalf or t.FailNow fail the test, like a
// returned non-nil error fails a function, so they need no Wait. The calls
// count on a *testing.T, *testing.B, *testing.F, testing.TB or a struct
// embedding one, in a test, a helper or a subtest. Every success path waits,
// and a deferred Wait runs when the test fails. A t.Fatal before the start
// ends nothing, since nothing has started, and a TryGo reads t.FailNow as a
// call that returns, so its path goes on to the Wait. A literal called where
// it is written or through a local variable runs on its caller's goroutine, so
// a t.Fatal in it ends the caller's path as one written in place would. A
// start inside such a literal counts as a start written in place when the
// body holding it calls it where it is written, or through a local used only
// in calls made outside a defer or go statement, at any depth of such literals
// and in a t.Run or b.Run body that holds the group. A t.Run body that calls
// t.Fatal on a parent test, directly, in a literal it calls or from a nested
// t.Run, ends the parent's path too, since t.Run stops its caller then, or the
// test binary panics when a parallel subtest is in the chain. That
// holds as well when a t.Run body, for a group declared above it, reaches the
// start through a literal it calls or a nested t.Run body, each t.Run body
// written as the t.Run argument or saved to a local used only as that argument,
// when the test failed is declared before the first t.Run body below the
// group's declaration.
package fixture

import (
	"sync"
	"testing"

	"golang.org/x/sync/errgroup"
)

func TestWaitThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	if testing.Short() {
		wg.Wait()
		return
	}
	t.Fatal("not short")
}

func TestFatalfInDefault(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	switch {
	case testing.Short():
		wg.Wait()
	default:
		t.Fatalf("mode %v", testing.Verbose())
	}
}

func TestDeferredWaitBeforeFatal(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	defer wg.Wait()
	if testing.Short() {
		t.Fatal("short")
	}
}

func BenchmarkWaitThenFailNow(b *testing.B) {
	var wg sync.WaitGroup
	wg.Go(work)
	if testing.Short() {
		wg.Wait()
		return
	}
	b.FailNow()
}

func waitThenFatalTB(tb testing.TB) {
	var wg sync.WaitGroup
	wg.Go(work)
	if testing.Short() {
		wg.Wait()
		return
	}
	tb.Fatal("not short")
}

type fatalSuite struct {
	*testing.T
}

func (s fatalSuite) waitThenFatal() {
	var wg sync.WaitGroup
	wg.Go(work)
	if testing.Short() {
		wg.Wait()
		return
	}
	s.Fatal("not short")
}

func TestFatalHelpers(t *testing.T) {
	waitThenFatalTB(t)
	fatalSuite{T: t}.waitThenFatal()
}

func FuzzWaitThenFatal(f *testing.F) {
	var wg sync.WaitGroup
	wg.Go(work)
	if testing.Short() {
		wg.Wait()
		return
	}
	f.Fatal("not short")
}

func waitThenFailNowTB(tb testing.TB) {
	var wg sync.WaitGroup
	wg.Go(work)
	if testing.Short() {
		wg.Wait()
		return
	}
	tb.FailNow()
}

func waitThenFatalfTB(tb testing.TB) {
	var wg sync.WaitGroup
	wg.Go(work)
	if testing.Short() {
		wg.Wait()
		return
	}
	tb.Fatalf("mode %v", testing.Verbose())
}

type fatalTBSuite struct {
	testing.TB
}

func (s fatalTBSuite) waitThenFatal() {
	var wg sync.WaitGroup
	wg.Go(work)
	if testing.Short() {
		wg.Wait()
		return
	}
	s.Fatal("not short")
}

func TestFatalInSubtest(t *testing.T) {
	waitThenFailNowTB(t)
	waitThenFatalfTB(t)
	fatalTBSuite{TB: t}.waitThenFatal()
	t.Run("fatal", func(t *testing.T) {
		var wg sync.WaitGroup
		wg.Go(work)
		if testing.Short() {
			wg.Wait()
			return
		}
		t.Fatal("not short")
	})
}

func TestSubtestWaitsThenFatal(t *testing.T) {
	t.Run("fatal", func(t *testing.T) {
		var wg sync.WaitGroup
		wg.Go(work)
		wg.Wait()
		t.Fatal("after wait")
	})
}

func TestFatalBeforeStartInSubtest(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		t.Fatal("always")
		wg.Go(work)
		wg.Wait()
	})
}

func TestTryGoFailNowBeforeWait(t *testing.T) {
	var g errgroup.Group
	g.TryGo(func() error { return nil })
	t.FailNow()
	_ = g.Wait()
}

func TestFatalInsideCleanupAfterStart(t *testing.T) {
	var wg sync.WaitGroup
	t.Cleanup(func() {
		wg.Go(work)
		t.Fatal("cleanup failed")
	})
}

func TestFatalInsideDeferAfterStart(t *testing.T) {
	var wg sync.WaitGroup
	defer func() {
		wg.Go(work)
		t.Fatal("deferred failed")
	}()
}

func TestFatalInsideSubtestAfterStart(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		wg.Go(work)
		t.Fatal("subtest failed")
	})
}

func TestCalledLiteralFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	func() {
		if testing.Short() {
			t.Fatal("x")
		} else {
			wg.Wait()
		}
	}()
}

// TestSavedLiteralFatalOrWait replaces the saved literal only after the call,
// so the call runs the literal that may t.Fatal.
func TestSavedLiteralFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wait := func() {
		if testing.Short() {
			t.Fatal("x")
		} else {
			wg.Wait()
		}
	}
	wg.Go(work)
	wait()
	wait = func() {}
	_ = wait
}

func TestDeferredLiteralCallsFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	defer func() {
		func() {
			if testing.Short() {
				t.Fatal("x")
			} else {
				wg.Wait()
			}
		}()
	}()
}

func TestNestedCalledLiteralFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	func() {
		func() {
			if testing.Short() {
				t.Fatal("x")
			} else {
				wg.Wait()
			}
		}()
	}()
}

func TestSubtestStartThenCalledLiteralFatalOrWait(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var wg sync.WaitGroup
		wg.Go(work)
		func() {
			if testing.Short() {
				t.Fatal("x")
			} else {
				wg.Wait()
			}
		}()
	})
}

func BenchmarkSubStartThenCalledLiteralFatalOrWait(b *testing.B) {
	b.Run("x", func(b *testing.B) {
		var wg sync.WaitGroup
		wg.Go(work)
		func() {
			if testing.Short() {
				b.Fatal("x")
			} else {
				wg.Wait()
			}
		}()
	})
}

func TestCalledLiteralFailNowOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	func() {
		if testing.Short() {
			t.FailNow()
		} else {
			wg.Wait()
		}
	}()
}

func TestCalledLiteralFatalfOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	func() {
		if testing.Short() {
			t.Fatalf("mode %v", testing.Verbose())
		} else {
			wg.Wait()
		}
	}()
}

func calledLiteralFatalOrWaitTB(tb testing.TB) {
	var wg sync.WaitGroup
	wg.Go(work)
	func() {
		if testing.Short() {
			tb.Fatal("x")
		} else {
			wg.Wait()
		}
	}()
}

func BenchmarkCalledLiteralFatalOrWait(b *testing.B) {
	var wg sync.WaitGroup
	wg.Go(work)
	func() {
		if testing.Short() {
			b.Fatal("x")
		} else {
			wg.Wait()
		}
	}()
}

func TestCalledLiteralTakesTFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	func(t *testing.T) {
		if testing.Short() {
			t.Fatal("x")
		} else {
			wg.Wait()
		}
	}(t)
}

func TestStartInCalledLiteralThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	func() { wg.Go(work) }()
	func() {
		if testing.Short() {
			t.Fatal("x")
		} else {
			wg.Wait()
		}
	}()
}

func TestStartInSavedLiteralThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	start := func() { wg.Go(work) }
	start()
	func() {
		if testing.Short() {
			t.Fatal("x")
		} else {
			wg.Wait()
		}
	}()
}

func TestStartInDeclaredLiteralThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	var start = func() { wg.Go(work) }
	start()
	func() {
		if testing.Short() {
			t.Fatal("x")
		} else {
			wg.Wait()
		}
	}()
}

func TestErrgroupStartInCalledLiteralThenFatal(t *testing.T) {
	var g errgroup.Group
	func() { g.Go(func() error { return nil }) }()
	func() {
		if testing.Short() {
			t.Fatal("x")
		} else {
			_ = g.Wait()
		}
	}()
}

func TestStartInNestedCalledLiteralThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	func() {
		func() {
			wg.Go(work)
		}()
	}()
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

// TestSubtestStartInCalledLiteralThenFatal holds the group in the subtest, so
// the t.Fatal ends the subtest's own path.
func TestSubtestStartInCalledLiteralThenFatal(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var wg sync.WaitGroup
		func() {
			wg.Go(work)
		}()
		func() {
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		}()
	})
}

func TestSavedStartCalledInsideCalledLiteralThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	start := func() {
		wg.Go(work)
	}
	func() { start() }()
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

func BenchmarkSubStartInCalledLiteralThenFatal(b *testing.B) {
	b.Run("x", func(b *testing.B) {
		var wg sync.WaitGroup
		func() {
			wg.Go(work)
		}()
		func() {
			if testing.Short() {
				b.Fatal("short")
			} else {
				wg.Wait()
			}
		}()
	})
}

func TestStartThreeCalledLiteralsDownThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	func() {
		func() {
			func() {
				wg.Go(work)
			}()
		}()
	}()
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

// TestNestedSavedStartCalledInPlaceThenFatal saves the start in a local
// declared inside the called literal and only calls it there.
func TestNestedSavedStartCalledInPlaceThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	func() {
		start := func() {
			wg.Go(work)
		}
		start()
	}()
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

func TestSubtestStartInNestedCalledLiteralThenFatal(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var wg sync.WaitGroup
		func() {
			func() {
				wg.Go(work)
			}()
		}()
		func() {
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		}()
	})
}

func TestSavedStartCalledThenWaitedInsideCalledLiteral(t *testing.T) {
	var wg sync.WaitGroup
	start := func() {
		wg.Go(work)
	}
	func() {
		start()
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

func TestSavedStartWaitedInsideCalledLiteral(t *testing.T) {
	var wg sync.WaitGroup
	start := func() {
		wg.Go(work)
	}
	func() {
		start()
		wg.Wait()
	}()
}

// TestUnnamedSubtestCallsParentFatal needs no Wait on the t.Fatal path: a
// subtest that calls t.Fatal on its parent ends the parent too, since t.Run
// then stops the parent's goroutine.
func TestUnnamedSubtestCallsParentFatal(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	t.Run("wait", func(*testing.T) {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func TestSubtestCallsParentFatal(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	t.Run("wait", func(st *testing.T) {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func TestSubtestCallsParentFailNowInCalledLiteral(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	t.Run("wait", func(st *testing.T) {
		if testing.Short() {
			func() { t.FailNow() }()
		} else {
			wg.Wait()
		}
	})
}

func TestSubtestCallsSavedParentFatalf(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	fail := func() { t.Fatalf("short %d", 1) }
	t.Run("wait", func(st *testing.T) {
		if testing.Short() {
			fail()
		} else {
			wg.Wait()
		}
	})
}

// TestNestedSubtestCallsGrandparentFatal needs no Wait on the t.Fatal path:
// each t.Run up the chain stops its caller until the test that failed.
func TestNestedSubtestCallsGrandparentFatal(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	t.Run("outer", func(outer *testing.T) {
		outer.Run("inner", func(inner *testing.T) {
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	})
}

func TestNestedSubtestCallsHolderFatal(t *testing.T) {
	t.Run("outer", func(outer *testing.T) {
		var wg sync.WaitGroup
		wg.Go(work)
		outer.Run("inner", func(inner *testing.T) {
			if testing.Short() {
				outer.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	})
}

func TestNestedSubtestInHolderCallsTestFatal(t *testing.T) {
	t.Run("outer", func(outer *testing.T) {
		var wg sync.WaitGroup
		wg.Go(work)
		outer.Run("inner", func(*testing.T) {
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	})
}

func TestSubtestCallsParentTBFatal(t *testing.T) {
	var tb testing.TB = t
	var wg sync.WaitGroup
	wg.Go(work)
	t.Run("wait", func(*testing.T) {
		if testing.Short() {
			tb.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func TestSubtestCallsCopiedParentFatal(t *testing.T) {
	parent := t
	var wg sync.WaitGroup
	wg.Go(work)
	t.Run("wait", func(*testing.T) {
		if testing.Short() {
			parent.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func TestSubtestInCalledLiteralCallsParentFatal(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	func() {
		t.Run("wait", func(*testing.T) {
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	}()
}

func TestSavedSubtestBodyCallsParentFatal(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	body := func(*testing.T) {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}
	t.Run("wait", body)
}

func runSubtestParentFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	t.Run("wait", func(*testing.T) {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func TestHelperSubtestCallsParentFatal(t *testing.T) {
	runSubtestParentFatalOrWait(t)
}

func TestDeferredSubtestCallsParentFatal(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	defer func() {
		t.Run("wait", func(*testing.T) {
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	}()
}

func TestSubtestDefersParentFatalInLiteral(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	t.Run("wait", func(*testing.T) {
		if testing.Short() {
			defer func() { t.Fatal("short") }()
			return
		}
		wg.Wait()
	})
}

// TestDefersFatalInLiteralOrWait is the test-body form of
// TestSubtestDefersParentFatalInLiteral.
func TestDefersFatalInLiteralOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work)
	if testing.Short() {
		defer func() { t.Fatal("short") }()
		return
	}
	wg.Wait()
}

// TestStartInCalledLiteralParentFatal needs no Wait on the t.Fatal path: the
// subtest starts the goroutine in a literal it calls, and the t.Fatal on the
// parent that holds the group stops the parent too.
func TestStartInCalledLiteralParentFatal(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		func() {
			wg.Go(work)
		}()
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func TestStartTwoLiteralsDownParentFatal(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		func() {
			func() {
				wg.Go(work)
			}()
		}()
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func TestStartTwoLiteralsDownParentFatalInLiteral(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		func() {
			func() {
				wg.Go(work)
			}()
		}()
		func() {
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		}()
	})
}

func TestStartInSavedLiteralParentFatal(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		start := func() { wg.Go(work) }
		start()
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// TestNestedStartInCalledLiteralTestFatal needs no Wait on the t.Fatal path:
// each t.Run up the chain stops its caller until the test holding the group.
func TestNestedStartInCalledLiteralTestFatal(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("outer", func(outer *testing.T) {
		outer.Run("inner", func(inner *testing.T) {
			func() {
				wg.Go(work)
			}()
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	})
}

func TestStartInCalledLiteralParentFatalInNestedSubtest(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		func() {
			wg.Go(work)
		}()
		st.Run("y", func(*testing.T) {
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	})
}

func TestStartInCalledLiteralCopiedParentFatal(t *testing.T) {
	parent := t
	var wg sync.WaitGroup
	t.Run("x", func(*testing.T) {
		func() {
			wg.Go(work)
		}()
		if testing.Short() {
			parent.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// TestStartInCalledLiteralTBParentFatal needs no Wait on the t.Fatal path: the
// testing.TB local holds the test that holds the group.
func TestStartInCalledLiteralTBParentFatal(t *testing.T) {
	var tb testing.TB = t
	var wg sync.WaitGroup
	t.Run("x", func(*testing.T) {
		func() {
			wg.Go(work)
		}()
		if testing.Short() {
			tb.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// TestRunBodyGroupStartInNestedCalledLiteralHolderFatal needs no Wait on the
// outer.Fatal path: outer.Run stops the outer body, which holds the group.
func TestRunBodyGroupStartInNestedCalledLiteralHolderFatal(t *testing.T) {
	t.Run("outer", func(outer *testing.T) {
		var wg sync.WaitGroup
		outer.Run("inner", func(*testing.T) {
			func() {
				wg.Go(work)
			}()
			if testing.Short() {
				outer.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	})
}

// TestRunBodyGroupStartInNestedCalledLiteralTestFatal needs no Wait on the
// t.Fatal path: each t.Run up the chain stops its caller, the outer body
// holding the group included.
func TestRunBodyGroupStartInNestedCalledLiteralTestFatal(t *testing.T) {
	t.Run("outer", func(outer *testing.T) {
		var wg sync.WaitGroup
		outer.Run("inner", func(*testing.T) {
			func() {
				wg.Go(work)
			}()
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	})
}

// TestRunBodyGroupStartInCalledLiteralUnderTestRunFatal needs no Wait on the
// t.Fatal path: the inner subtest's parent is the test, which failed, so the
// t.Run in the outer body stops the outer body too.
func TestRunBodyGroupStartInCalledLiteralUnderTestRunFatal(t *testing.T) {
	t.Run("outer", func(*testing.T) {
		var wg sync.WaitGroup
		t.Run("inner", func(*testing.T) {
			func() {
				wg.Go(work)
			}()
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	})
}

// TestParallelStartInCalledLiteralParentFatal needs no Wait on the t.Fatal
// path: a parallel subtest that fails its parent panics the test binary.
func TestParallelStartInCalledLiteralParentFatal(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		st.Parallel()
		func() {
			wg.Go(work)
		}()
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func TestStartUnderParallelSubtestParentFatal(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("outer", func(outer *testing.T) {
		outer.Parallel()
		outer.Run("inner", func(*testing.T) {
			func() {
				wg.Go(work)
			}()
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	})
}

func TestLocalHoldsStartLiteralAndParentFatal(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(*testing.T) {
		run := func() {
			func() {
				wg.Go(work)
			}()
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		}
		run()
	})
}

func TestStartInNestedSubtestThenParentFatal(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		st.Run("y", func(*testing.T) {
			wg.Go(work)
		})
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// TestStartInNestedParallelSubtestThenParentFatal needs no Wait on the
// t.Fatal path: x is not parallel, so its t.Fatal on the test fails x and
// t.Run stops the test too, whatever y does. Its Wait path leaks, since y
// starts only after x returns,
// which is the known miss TestParallelSubtestOneLevelDown (ENG-802).
func TestStartInNestedParallelSubtestThenParentFatal(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		st.Run("y", func(yt *testing.T) {
			yt.Parallel()
			wg.Go(work)
		})
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func TestStartInSavedNestedSubtestThenParentFatal(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		y := func(*testing.T) { wg.Go(work) }
		st.Run("y", y)
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func TestSavedSubtestBodyStartsThenParentFatal(t *testing.T) {
	var wg sync.WaitGroup
	body := func(st *testing.T) {
		func() { wg.Go(work) }()
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}
	t.Run("x", body)
}

func TestStartTwoSubtestsDownThenParentFatal(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		st.Run("y", func(yt *testing.T) {
			yt.Run("z", func(*testing.T) {
				wg.Go(work)
			})
		})
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func TestSavedSubtestBodyRunTwiceStartsThenParentFatal(t *testing.T) {
	var wg sync.WaitGroup
	body := func(*testing.T) {
		func() { wg.Go(work) }()
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}
	t.Run("x", body)
	t.Run("x2", body)
}
