// A t.Fatal on one path does not excuse the other paths: a start that no path
// waits on is still reported. A helper that fails the test is a call that
// returns, so the path goes on past it, and a subtest that fails ends only the
// subtest, so t.Run returns and its parent goes on without waiting. A start in
// a deferred or t.Cleanup literal runs after the t.Fatal, so that t.Fatal
// excuses nothing, even when the t.Fatal sits in a literal the test calls. A
// t.Fatal on the subtest after a start in a literal that a t.Run or b.Run body
// calls, or in a t.Run body it runs, fails only the subtest, so the parent goes
// on without waiting. A start in a literal held by
// a local runs where the local is called, so a Wait before that call, or a
// deferred or other indirect call, leaves it unwaited, at any depth of called
// literals. A start inside a called literal is read as written in place only
// in the test's body or in a t.Run or b.Run body that declares the group, not
// in a deferred, t.Cleanup, goroutine or callback literal. A t.Fatal on a
// parent test is read as ending only the subtest when it runs under b.Run,
// when the test it fails is a subtest below the body holding the start or,
// for a start inside a literal a subtest calls or a t.Run body it runs, a test
// variable declared inside the first t.Run body below the group's declaration,
// or when a saved t.Run body also runs some other way, such as in a go
// statement, or
// when it is reached through a field, a struct that embeds it, a parameter of
// a literal the subtest calls, or a variable assigned after its declaration or
// used by address, or when it runs in a goroutine or a t.Cleanup literal, so
// the holder goes on without waiting.
package fixture

import (
	"sync"
	"testing"

	"golang.org/x/sync/errgroup"
)

func TestFatalNoWaitAnywhere(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	if testing.Short() {
		t.Fatal("short")
	}
}

func mustFailNow(t *testing.T) { t.Fatal("always") }

func TestHelperFailsNoWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	mustFailNow(t)
}

func TestSubtestFailsInsteadOfWaiting(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	t.Run("wait", func(t *testing.T) {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func TestDeferredStartThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	defer func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	}()
	t.Fatal("before the deferred start runs")
}

func TestCleanupStartThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	t.Cleanup(func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	})
	t.Fatal("before the cleanup start runs")
}

func TestSubtestCallsLiteralFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	t.Run("wait", func(t *testing.T) {
		func() {
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		}()
	})
}

func TestDeferredStartThenCalledLiteralFatal(t *testing.T) {
	var wg sync.WaitGroup
	defer func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	}()
	func() {
		if testing.Short() {
			t.Fatal("before the deferred start runs")
		} else {
			wg.Wait()
		}
	}()
}

func TestSubtestCallsSavedLiteralFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	t.Run("wait", func(t *testing.T) {
		wait := func() {
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		}
		wait()
	})
}

func TestSubtestCallsNestedLiteralFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	t.Run("wait", func(t *testing.T) {
		func() {
			func() {
				if testing.Short() {
					t.Fatal("short")
				} else {
					wg.Wait()
				}
			}()
		}()
	})
}

func BenchmarkSubCallsLiteralFatalOrWait(b *testing.B) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	b.Run("wait", func(b *testing.B) {
		func() {
			if testing.Short() {
				b.Fatal("short")
			} else {
				wg.Wait()
			}
		}()
	})
}

func TestCleanupStartThenCalledLiteralFatal(t *testing.T) {
	var wg sync.WaitGroup
	t.Cleanup(func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	})
	func() {
		if testing.Short() {
			t.Fatal("before the cleanup start runs")
		} else {
			wg.Wait()
		}
	}()
}

func TestDeferredStartThenNestedLiteralFatal(t *testing.T) {
	var wg sync.WaitGroup
	defer func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	}()
	func() {
		func() {
			if testing.Short() {
				t.Fatal("before the deferred start runs")
			} else {
				wg.Wait()
			}
		}()
	}()
}

func TestCalledLiteralFatalNoWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	func() {
		if testing.Short() {
			t.Fatal("short")
		}
	}()
}

// BenchmarkUnnamedSubCallsParentFatalOrWait leaks on the b.Fatal path: b.Run
// returns to the parent even when its body calls the parent's b.Fatal.
func BenchmarkUnnamedSubCallsParentFatalOrWait(b *testing.B) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	b.Run("wait", func(*testing.B) {
		if testing.Short() {
			b.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// TestSavedStartDeferredThenCalledLiteralFatal leaks on the t.Fatal path: the
// literal holding the start runs only when the test returns, after t.Fatal.
func TestSavedStartDeferredThenCalledLiteralFatal(t *testing.T) {
	var wg sync.WaitGroup
	start := func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	}
	defer start()
	func() {
		if testing.Short() {
			t.Fatal("before the deferred start runs")
		} else {
			wg.Wait()
		}
	}()
}

// TestSavedStartCalledAndDeferredThenCalledLiteralFatal leaks on the t.Fatal
// path: the deferred call starts a second goroutine after t.Fatal.
func TestSavedStartCalledAndDeferredThenCalledLiteralFatal(t *testing.T) {
	var wg sync.WaitGroup
	start := func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	}
	start()
	defer start()
	func() {
		if testing.Short() {
			t.Fatal("before the deferred start runs")
		} else {
			wg.Wait()
		}
	}()
}

// TestSavedStartCalledAfterCalledLiteralFatalOrWait leaks: the start runs
// when start() is called, after the only Wait.
func TestSavedStartCalledAfterCalledLiteralFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	start := func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	}
	func() {
		if testing.Short() {
			t.Fatal("x")
		} else {
			wg.Wait()
		}
	}()
	start()
}

// TestSavedStartDeferredBeforeCalledThenFatal leaks on the t.Fatal path: the
// deferred call starts a second goroutine after t.Fatal, whichever call is
// written first.
func TestSavedStartDeferredBeforeCalledThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	start := func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	}
	defer start()
	start()
	func() {
		if testing.Short() {
			t.Fatal("before the deferred start runs")
		} else {
			wg.Wait()
		}
	}()
}

// TestSavedStartCleanupBeforeCalledThenFatal leaks on the t.Fatal path: the
// cleanup starts a second goroutine after t.Fatal.
func TestSavedStartCleanupBeforeCalledThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	start := func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	}
	t.Cleanup(start)
	start()
	func() {
		if testing.Short() {
			t.Fatal("before the cleanup start runs")
		} else {
			wg.Wait()
		}
	}()
}

// TestCalledStartThenSubtestCallsLiteralFatalOrWait leaks on the t.Fatal path:
// the t.Fatal fails only the subtest, and the parent goes on without waiting.
func TestCalledStartThenSubtestCallsLiteralFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	}()
	t.Run("wait", func(t *testing.T) {
		func() {
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		}()
	})
}

// TestHandedStartThenCalledLiteralFatal leaks on the t.Fatal path: the literal
// holding the start goes to another function, which may run it at any time.
func TestHandedStartThenCalledLiteralFatal(t *testing.T) {
	var wg sync.WaitGroup
	ignore(func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	})
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

// TestGoStatementStartThenCalledLiteralFatal leaks on the t.Fatal path: the
// literal holding the start runs on a goroutine of its own.
func TestGoStatementStartThenCalledLiteralFatal(t *testing.T) {
	var wg sync.WaitGroup
	go func() { // want `TS-C02: this go statement starts a goroutine nobody owns`
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	}()
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

// TestSavedStartCalledInsideLiteralThenFatal leaks on the t.Fatal path: the
// saved literal is called only inside a deferred literal, after t.Fatal.
func TestSavedStartCalledInsideLiteralThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	start := func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	}
	defer func() { start() }()
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

// TestSavedStartPassedToCleanupThenFatal leaks on the t.Fatal path: the saved
// literal runs as a cleanup, after t.Fatal.
func TestSavedStartPassedToCleanupThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	start := func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	}
	start()
	t.Cleanup(start)
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

// TestSavedStartGoStatementThenFatal leaks on the t.Fatal path: the saved
// literal also runs on a goroutine of its own.
func TestSavedStartGoStatementThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	start := func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	}
	start()
	go start() // want `TS-C02: this go statement starts a goroutine nobody owns`
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

// TestSavedStartReassignedThenFatal is reported: the local holds a second
// literal, so the call is not known to run the one holding the start.
func TestSavedStartReassignedThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	start := func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	}
	if testing.Short() {
		start = func() {}
	}
	start()
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

// TestReassignedToStartThenFatal is reported: the start sits in the second
// literal the local holds.
func TestReassignedToStartThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	start := func() {}
	start = func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	}
	start()
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

// TestTryGoInCalledLiteralThenFatal is reported: a TryGo needs a Wait on some
// path, and the t.Fatal path goes on to none.
func TestTryGoInCalledLiteralThenFatal(t *testing.T) {
	var g errgroup.Group
	func() {
		g.TryGo(func() error { return nil }) // want `TS-C02: this TryGo call starts a goroutine, but no Wait on the group is reached`
	}()
	func() {
		t.Fatal("always")
	}()
}

// BenchmarkCalledStartThenSubCallsLiteralFatalOrWait leaks on the b.Fatal
// path: the b.Fatal fails only the sub-benchmark, and the parent goes on
// without waiting.
func BenchmarkCalledStartThenSubCallsLiteralFatalOrWait(b *testing.B) {
	var wg sync.WaitGroup
	func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	}()
	b.Run("wait", func(b *testing.B) {
		func() {
			if testing.Short() {
				b.Fatal("short")
			} else {
				wg.Wait()
			}
		}()
	})
}

// TestHandedErrgroupStartThenCalledLiteralFatal leaks on the t.Fatal path: the
// literal holding the start goes to another function.
func TestHandedErrgroupStartThenCalledLiteralFatal(t *testing.T) {
	var g errgroup.Group
	ignore(func() {
		g.Go(func() error { return nil }) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	})
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			_ = g.Wait()
		}
	}()
}

// TestDeferredErrgroupStartThenCalledLiteralFatal leaks on the t.Fatal path:
// the literal holding the start runs only when the test returns.
func TestDeferredErrgroupStartThenCalledLiteralFatal(t *testing.T) {
	var g errgroup.Group
	defer func() {
		g.Go(func() error { return nil }) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	}()
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			_ = g.Wait()
		}
	}()
}

// TestStartInDeferInsideCalledLiteralThenFatal is reported: a start in a
// deferred literal is not read as written in place at any depth.
func TestStartInDeferInsideCalledLiteralThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	func() {
		defer func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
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

// TestNestedSavedStartPassedToCleanupThenFatal leaks on the t.Fatal path: the
// saved literal inside the called literal also runs as a cleanup, after
// t.Fatal.
func TestNestedSavedStartPassedToCleanupThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	func() {
		start := func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		}
		start()
		t.Cleanup(start)
	}()
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

// TestNestedSavedStartCalledAfterWait leaks: inside the called literal, the
// start runs when start() is called, after the only Wait.
func TestNestedSavedStartCalledAfterWait(t *testing.T) {
	var wg sync.WaitGroup
	func() {
		start := func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		}
		wg.Wait()
		start()
	}()
}

// TestSubtestSavedStartCalledInsideLiteralAfterWait leaks: the start runs when
// the subtest's called literal calls start(), after the only Wait.
func TestSubtestSavedStartCalledInsideLiteralAfterWait(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var wg sync.WaitGroup
		start := func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		}
		wg.Wait()
		func() { start() }()
	})
}

// TestGoStatementInsideCalledLiteralThenFatal leaks on the t.Fatal path: the
// literal holding the start runs on a goroutine of its own, one called literal
// down.
func TestGoStatementInsideCalledLiteralThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	func() {
		go func() { // want `TS-C02: this go statement starts a goroutine nobody owns`
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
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

// TestCleanupInsideCalledLiteralThenFatal leaks on the t.Fatal path: the
// cleanup literal registered one called literal down runs after t.Fatal.
func TestCleanupInsideCalledLiteralThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	func() {
		t.Cleanup(func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		})
	}()
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

// TestHandedInsideCalledLiteralThenFatal leaks on the t.Fatal path: the
// literal holding the start goes to another function, one called literal down.
func TestHandedInsideCalledLiteralThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	func() {
		ignore(func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		})
	}()
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

// TestNestedSavedStartHandedThenFatal leaks on the t.Fatal path: the saved
// literal inside the called literal also goes to another function.
func TestNestedSavedStartHandedThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	func() {
		start := func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		}
		start()
		ignore(start)
	}()
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

// TestNestedSavedStartDeferredThenFatal leaks on the t.Fatal path: the saved
// literal inside the called literal is also deferred there.
func TestNestedSavedStartDeferredThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	func() {
		start := func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		}
		start()
		defer start()
	}()
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

// TestNestedSavedStartGoStatementThenFatal leaks on the t.Fatal path: the
// saved literal inside the called literal also runs on a goroutine of its own.
func TestNestedSavedStartGoStatementThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	func() {
		start := func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		}
		start()
		go start() // want `TS-C02: this go statement starts a goroutine nobody owns`
	}()
	func() {
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

// TestCalledLiteralInsideDeferThenFatal leaks on the t.Fatal path: the called
// literal holding the start sits in a deferred literal, so it runs after
// t.Fatal.
func TestCalledLiteralInsideDeferThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	defer func() {
		func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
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

// TestStartInDeferTwoLiteralsDownThenFatal leaks on the t.Fatal path: the
// deferred literal two called literals down runs after t.Fatal.
func TestStartInDeferTwoLiteralsDownThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	func() {
		func() {
			defer func() {
				wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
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

// TestSubtestStartInDeferInsideCalledLiteralThenFatal leaks on the t.Fatal
// path: in the subtest, the deferred literal one called literal down runs
// after t.Fatal.
func TestSubtestStartInDeferInsideCalledLiteralThenFatal(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var wg sync.WaitGroup
		func() {
			defer func() {
				wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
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

// TestNestedCalledStartThenSubtestCallsLiteralFatalOrWait leaks on the
// t.Fatal path: the start two called literals down runs in the parent, and the
// t.Fatal fails only the subtest.
func TestNestedCalledStartThenSubtestCallsLiteralFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	func() {
		func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		}()
	}()
	t.Run("wait", func(t *testing.T) {
		func() {
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		}()
	})
}

// TestFatalInGoroutineAfterNestedStart leaks b's goroutine: the t.Fatal runs
// on a's goroutine, not the test's.
func TestFatalInGoroutineAfterNestedStart(t *testing.T) {
	var a, b sync.WaitGroup
	a.Go(func() {
		func() {
			b.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		}()
		t.Fatal("x")
	})
	a.Wait()
}

// TestFatalInDeferAfterNestedStart leaks the goroutine: the nested reading
// covers the test body and t.Run or b.Run bodies, not a deferred literal.
func TestFatalInDeferAfterNestedStart(t *testing.T) {
	var wg sync.WaitGroup
	defer func() {
		func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		}()
		t.Fatal("x")
	}()
}

// TestFatalInCleanupAfterNestedStart leaks the goroutine: the nested reading
// does not cover a t.Cleanup literal.
func TestFatalInCleanupAfterNestedStart(t *testing.T) {
	var wg sync.WaitGroup
	t.Cleanup(func() {
		func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		}()
		t.Fatal("x")
	})
}

func handle(func()) {}

// TestFatalInCallbackAfterNestedStart leaks the goroutine: the callee may run
// the literal anywhere.
func TestFatalInCallbackAfterNestedStart(t *testing.T) {
	var wg sync.WaitGroup
	handle(func() {
		func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		}()
		t.Fatal("x")
	})
}

type runner struct{}

func (runner) Run(string, func(*testing.T)) {}

// TestFatalInOtherRunAfterNestedStart leaks the goroutine: only the testing
// package's t.Run and b.Run bodies get the nested reading.
func TestFatalInOtherRunAfterNestedStart(t *testing.T) {
	var wg sync.WaitGroup
	runner{}.Run("x", func(t *testing.T) {
		func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		}()
		t.Fatal("x")
	})
}

// TestParentGroupStartInSubtestCalledLiteralThenFatal leaks on the t.Fatal
// path: the t.Fatal ends only the subtest, and the parent that holds the
// group returns without waiting.
func TestParentGroupStartInSubtestCalledLiteralThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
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

// TestParentGroupStartTwoLiteralsDownInSubtestThenFatal leaks: the same, two
// literals deep.
func TestParentGroupStartTwoLiteralsDownInSubtestThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(t *testing.T) {
		func() {
			func() {
				wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
			}()
		}()
		t.Fatal("x")
	})
}

// BenchmarkSubCallsParentFatalOrWait leaks on the b.Fatal path: b.Run returns
// to the parent even when its body calls the parent's b.Fatal.
func BenchmarkSubCallsParentFatalOrWait(b *testing.B) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	b.Run("wait", func(sb *testing.B) {
		if testing.Short() {
			b.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func BenchmarkSubCallsParentFatalInCalledLiteral(b *testing.B) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	b.Run("wait", func(sb *testing.B) {
		if testing.Short() {
			func() { b.Fatal("short") }()
		} else {
			wg.Wait()
		}
	})
}

// TestNestedSubtestCallsMiddleFatalOrWait leaks on the t.Fatal path: the
// failed middle subtest returns from t.Run to the test, which goes on
// without waiting.
func TestNestedSubtestCallsMiddleFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	t.Run("outer", func(outer *testing.T) {
		outer.Run("inner", func(inner *testing.T) {
			if testing.Short() {
				outer.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	})
}

// TestSubtestCallsLiteralParamFatalOrWait leaks on the t.Fatal path: the
// literal fails the test it is handed, which is the subtest.
func TestSubtestCallsLiteralParamFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	fail := func(ft *testing.T) { ft.Fatal("short") }
	t.Run("wait", func(st *testing.T) {
		if testing.Short() {
			fail(st)
		} else {
			wg.Wait()
		}
	})
}

type fatalOwner struct{ t *testing.T }

// TestSubtestCallsFieldFatalOrWait leaks on the t.Fatal path: a field may
// hold the subtest, so its t.Fatal is read as ending only the subtest.
func TestSubtestCallsFieldFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	owner := fatalOwner{t: t}
	t.Run("wait", func(st *testing.T) {
		if testing.Short() {
			owner.t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// TestSubtestReassignsParentVarFatalOrWait leaks on the t.Fatal path: the
// local holds the subtest when it fails, so t.Run returns to the test.
func TestSubtestReassignsParentVarFatalOrWait(t *testing.T) {
	parent := t
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	t.Run("wait", func(st *testing.T) {
		parent = st
		if testing.Short() {
			parent.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func TestSubtestReassignsTestFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	t.Run("wait", func(st *testing.T) {
		t = st
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func BenchmarkSubCallsParentTBFatalOrWait(b *testing.B) {
	var tb testing.TB = b
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	b.Run("wait", func(*testing.B) {
		if testing.Short() {
			tb.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func BenchmarkSavedSubBodyCallsParentFatalOrWait(b *testing.B) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	body := func(*testing.B) {
		if testing.Short() {
			b.Fatal("short")
		} else {
			wg.Wait()
		}
	}
	b.Run("wait", body)
}

func BenchmarkSubInCalledLiteralCallsParentFatalOrWait(b *testing.B) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	func() {
		b.Run("wait", func(*testing.B) {
			if testing.Short() {
				b.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	}()
}

func TestSubtestCallsOwnFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	t.Run("wait", func(st *testing.T) {
		if testing.Short() {
			st.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func TestSubtestReassignsTBFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	var tb testing.TB = t
	t.Run("wait", func(st *testing.T) {
		tb = st
		if testing.Short() {
			tb.FailNow()
		} else {
			wg.Wait()
		}
	})
}

// TestNestedSubtestAssignsMiddleFatalOrWait leaks on the t.Fatal path: the
// local holds the middle subtest, which returns from t.Run to the test.
func TestNestedSubtestAssignsMiddleFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	var cur *testing.T
	t.Run("outer", func(outer *testing.T) {
		outer.Run("inner", func(inner *testing.T) {
			cur = outer
			if testing.Short() {
				cur.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	})
}

// TestSubtestCallsAddressedParentFatalOrWait leaks on the t.Fatal path: a
// pointer to the local may set it to the subtest before it fails.
func TestSubtestCallsAddressedParentFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	parent := t
	current := &parent
	t.Run("wait", func(st *testing.T) {
		*current = st
		if testing.Short() {
			parent.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

type embedsTest struct{ *testing.T }

func (e *embedsTest) set(t *testing.T) { e.T = t }

// TestSubtestSetsEmbeddedParentFatalOrWait leaks on the t.Fatal path: the
// struct's embedded test holds the subtest when it fails.
func TestSubtestSetsEmbeddedParentFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	owner := embedsTest{T: t}
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	t.Run("wait", func(st *testing.T) {
		owner.T = st
		if testing.Short() {
			owner.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func TestSubtestSetsEmbeddedParentByMethodFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	owner := embedsTest{T: t}
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	t.Run("wait", func(st *testing.T) {
		owner.set(st)
		if testing.Short() {
			owner.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

func TestSubtestSetsEmbeddedParentThroughCopyFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	owner := &embedsTest{T: t}
	alias := owner
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	t.Run("wait", func(st *testing.T) {
		alias.T = st
		if testing.Short() {
			owner.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

type embedsTB struct{ testing.TB }

func TestSubtestSetsEmbeddedTBParentFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	owner := embedsTB{TB: t}
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	t.Run("wait", func(st *testing.T) {
		owner.TB = st
		if testing.Short() {
			owner.FailNow()
		} else {
			wg.Wait()
		}
	})
}

// TestSubtestCleanupCallsParentFatalOrWait leaks on the t.Fatal path: the
// cleanup runs after the subtest's body, and the parent goes on.
func TestSubtestCleanupCallsParentFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	t.Run("wait", func(st *testing.T) {
		st.Cleanup(func() {
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	})
}

// TestSubtestGoroutineCallsParentFatalOrWait leaks on the t.Fatal path: the
// t.Fatal stops only the goroutine it runs on.
func TestSubtestGoroutineCallsParentFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
	t.Run("wait", func(st *testing.T) {
		done := make(chan struct{})
		go func() { // want `TS-C02: this go statement starts a goroutine nobody owns`
			defer close(done)
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		}()
		<-done
	})
}

// TestDeferredStartInSubtestParentFatalOrWait leaks on the t.Fatal path: the
// deferred literal starts the goroutine after the t.Fatal, so the t.Fatal
// excuses nothing.
func TestDeferredStartInSubtestParentFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		defer func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		}()
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// BenchmarkStartInCalledLiteralParentFatalOrWait leaks on the b.Fatal path:
// b.Run returns to the parent even when its body calls the parent's b.Fatal.
func BenchmarkStartInCalledLiteralParentFatalOrWait(b *testing.B) {
	var wg sync.WaitGroup
	b.Run("x", func(sb *testing.B) {
		func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		}()
		if testing.Short() {
			b.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// TestNestedStartInCalledLiteralOuterFatalOrWait leaks on the outer.Fatal
// path: it stops the inner and outer subtests, but the test holding the group
// goes on without waiting.
func TestNestedStartInCalledLiteralOuterFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("outer", func(outer *testing.T) {
		outer.Run("inner", func(inner *testing.T) {
			func() {
				wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
			}()
			if testing.Short() {
				outer.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	})
}

// BenchmarkStartTwoLiteralsDownParentFatalOrWait leaks on the b.Fatal path:
// b.Run returns to the parent, here with the start two literals deep.
func BenchmarkStartTwoLiteralsDownParentFatalOrWait(b *testing.B) {
	var wg sync.WaitGroup
	b.Run("x", func(*testing.B) {
		func() {
			func() {
				wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
			}()
		}()
		if testing.Short() {
			b.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// BenchmarkStartTwoLiteralsDownParentFatalInLiteralOrWait leaks on the b.Fatal
// path: b.Run returns to the parent, here with the b.Fatal in another called
// literal.
func BenchmarkStartTwoLiteralsDownParentFatalInLiteralOrWait(b *testing.B) {
	var wg sync.WaitGroup
	b.Run("x", func(*testing.B) {
		func() {
			func() {
				wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
			}()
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

// BenchmarkStartInSavedLiteralParentFatalOrWait leaks on the b.Fatal path:
// b.Run returns to the parent, here with the start in a saved literal.
func BenchmarkStartInSavedLiteralParentFatalOrWait(b *testing.B) {
	var wg sync.WaitGroup
	b.Run("x", func(*testing.B) {
		start := func() { wg.Go(work) } // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		start()
		if testing.Short() {
			b.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// BenchmarkStartInCalledLiteralTBParentFatalOrWait leaks on the tb.Fatal path:
// the testing.TB local holds the benchmark, and b.Run returns to it.
func BenchmarkStartInCalledLiteralTBParentFatalOrWait(b *testing.B) {
	var tb testing.TB = b
	var wg sync.WaitGroup
	b.Run("x", func(*testing.B) {
		func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		}()
		if testing.Short() {
			tb.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// TestRunBodyGroupStartInNestedCalledLiteralInnerFatalOrWait leaks on the
// inner.Fatal path: it ends only the inner subtest, and the outer body holding
// the group goes on without waiting.
func TestRunBodyGroupStartInNestedCalledLiteralInnerFatalOrWait(t *testing.T) {
	t.Run("outer", func(outer *testing.T) {
		var wg sync.WaitGroup
		outer.Run("inner", func(inner *testing.T) {
			func() {
				wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
			}()
			if testing.Short() {
				inner.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	})
}

// TestGoroutineStartInCalledLiteralParentFatalOrWait leaks on the t.Fatal
// path: the t.Fatal stops only the goroutine, and the subtest and its parent
// go on.
func TestGoroutineStartInCalledLiteralParentFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(*testing.T) {
		done := make(chan struct{})
		go func() { // want `TS-C02: this go statement starts a goroutine nobody owns`
			defer close(done)
			func() {
				wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
			}()
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		}()
		<-done
	})
}

// TestCleanupStartInCalledLiteralParentFatalOrWait leaks on the t.Fatal path:
// the t.Cleanup literal runs after the subtest body, and the parent goes on.
func TestCleanupStartInCalledLiteralParentFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		st.Cleanup(func() {
			func() {
				wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
			}()
			if testing.Short() {
				t.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	})
}

// TestStartInCalledLiteralReassignedParentFatalOrWait leaks on the t.Fatal
// path: the local holds the subtest by the time it fails.
func TestStartInCalledLiteralReassignedParentFatalOrWait(t *testing.T) {
	parent := t
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		parent = st
		func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		}()
		if testing.Short() {
			parent.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// TestStartInCalledLiteralShadowedParentFatalOrWait leaks on the t.Fatal path:
// the t in the body is a local holding the subtest.
func TestStartInCalledLiteralShadowedParentFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		t := st
		func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		}()
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// TestGoSubtestStartInCalledLiteralParentFatalOrWait leaks on the t.Fatal
// path: t.Run runs on another goroutine, so the test goes on.
func TestGoSubtestStartInCalledLiteralParentFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	go t.Run("x", func(*testing.T) { // want `TS-C02: this go statement starts a goroutine nobody owns`
		func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		}()
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// TestSubtestFatalAfterNestedStartInLiteralOrWait leaks on the st.Fatal path:
// the start is not written directly in the literal holding the st.Fatal, so
// that st.Fatal ends only the subtest.
func TestSubtestFatalAfterNestedStartInLiteralOrWait(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		func() {
			func() {
				wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
			}()
			if testing.Short() {
				st.Fatal("short")
			} else {
				wg.Wait()
			}
		}()
	})
}

// TestStartInNestedSubtestThenSubtestFatalOrWait leaks on the st.Fatal path:
// st.Fatal ends only the x subtest, and its parent goes on.
func TestStartInNestedSubtestThenSubtestFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		st.Run("y", func(*testing.T) {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		})
		if testing.Short() {
			st.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// BenchmarkStartInNestedSubThenParentFatalOrWait leaks on the b.Fatal path:
// b.Run returns to its caller whatever its body failed.
func BenchmarkStartInNestedSubThenParentFatalOrWait(b *testing.B) {
	var wg sync.WaitGroup
	b.Run("x", func(sb *testing.B) {
		sb.Run("y", func(*testing.B) {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		})
		if testing.Short() {
			b.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// TestStartInSavedNestedSubtestThenSubtestFatalOrWait leaks on the st.Fatal
// path: st.Fatal ends only the x subtest.
func TestStartInSavedNestedSubtestThenSubtestFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		y := func(*testing.T) { wg.Go(work) } // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		st.Run("y", y)
		if testing.Short() {
			st.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// TestSavedSubtestBodyStartsThenSubtestFatalOrWait leaks on the st.Fatal
// path: st.Fatal ends only the subtest, and the start is not written directly
// in the body holding it.
func TestSavedSubtestBodyStartsThenSubtestFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	body := func(st *testing.T) {
		func() { wg.Go(work) }() // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		if testing.Short() {
			st.Fatal("short")
		} else {
			wg.Wait()
		}
	}
	t.Run("x", body)
}

// BenchmarkSavedSubBodyStartsThenParentFatalOrWait leaks on the b.Fatal path:
// b.Run returns to its caller whatever its body failed.
func BenchmarkSavedSubBodyStartsThenParentFatalOrWait(b *testing.B) {
	var wg sync.WaitGroup
	body := func(*testing.B) {
		func() { wg.Go(work) }() // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		if testing.Short() {
			b.Fatal("short")
		} else {
			wg.Wait()
		}
	}
	b.Run("x", body)
}

// TestGoSavedSubtestBodyStartsThenParentFatalOrWait leaks on the t.Fatal path:
// t.Run runs on another goroutine, so the test goes on.
func TestGoSavedSubtestBodyStartsThenParentFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	body := func(*testing.T) {
		func() { wg.Go(work) }() // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}
	go t.Run("x", body) // want `TS-C02: this go statement starts a goroutine nobody owns`
}

// TestStartTwoSubtestsDownThenMiddleFatalOrWait leaks on the st.Fatal path:
// st.Fatal stops y and x, but t.Run returns to a test that goes on.
func TestStartTwoSubtestsDownThenMiddleFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		st.Run("y", func(yt *testing.T) {
			yt.Run("z", func(*testing.T) {
				wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
			})
			if testing.Short() {
				st.Fatal("short")
			} else {
				wg.Wait()
			}
		})
	})
}

// TestSavedNestedSubtestBodyStartsThenMiddleFatalOrWait leaks on the st.Fatal
// path: st.Fatal stops y and x, but t.Run returns to a test that goes on.
func TestSavedNestedSubtestBodyStartsThenMiddleFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		body := func(*testing.T) {
			func() { wg.Go(work) }() // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
			if testing.Short() {
				st.Fatal("short")
			} else {
				wg.Wait()
			}
		}
		st.Run("y", body)
	})
}

// TestSavedNestedSubtestBodyAlsoInGoParentFatalOrWait leaks: the go statement
// runs y on another goroutine, so the saved body does not run in place.
func TestSavedNestedSubtestBodyAlsoInGoParentFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		y := func(*testing.T) { wg.Go(work) } // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		st.Run("y", y)
		go y(st) // want `TS-C02: this go statement starts a goroutine nobody owns`
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// TestDeferredNestedSubtestStartsThenParentFatalOrWait leaks on the t.Fatal
// path: the deferred y subtest runs after t.Fatal, and nothing waits then.
func TestDeferredNestedSubtestStartsThenParentFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		defer st.Run("y", func(*testing.T) {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		})
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}

// TestDeferredSavedSubtestBodyStartsThenParentFatalOrWait leaks on the
// t.Fatal path: the deferred t.Run returns to a test that goes on.
func TestDeferredSavedSubtestBodyStartsThenParentFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	body := func(*testing.T) {
		func() { wg.Go(work) }() // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}
	defer t.Run("x", body)
}

// TestSavedSubtestBodyAlsoCleanupParentFatalOrWait leaks on the t.Fatal path:
// the t.Cleanup literal also calls body, after the test has failed.
func TestSavedSubtestBodyAlsoCleanupParentFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	body := func(*testing.T) {
		func() { wg.Go(work) }() // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}
	t.Run("x", body)
	t.Cleanup(func() { body(t) })
}

// TestCalledLiteralRunsSubtestThenTestFatalOrWait leaks on the t.Fatal path
// the same as with no literal around it: the literal runs on the test's
// goroutine, and its t.Fatal is not inside the t.Run body holding the start.
func TestCalledLiteralRunsSubtestThenTestFatalOrWait(t *testing.T) {
	var wg sync.WaitGroup
	func() {
		t.Run("y", func(*testing.T) {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		})
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	}()
}

// TestSubtestCalledLiteralRunsSubtestThenSubtestFatalOrWait leaks on the
// at.Fatal path, the same as with no literal around the at.Run call.
func TestSubtestCalledLiteralRunsSubtestThenSubtestFatalOrWait(t *testing.T) {
	t.Run("a", func(at *testing.T) {
		var wg sync.WaitGroup
		run := func() {
			at.Run("y", func(*testing.T) {
				wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
			})
			if testing.Short() {
				at.Fatal("short")
			} else {
				wg.Wait()
			}
		}
		run()
	})
}

// TestStartInNestedParallelSubtestThenParentFatal leaks on the Wait path:
// y is parallel, so it starts only after x returns, and x's Wait has
// already run. The t.Fatal path needs no Wait, since x is not parallel and
// its t.Fatal on the test stops the test too.
func TestStartInNestedParallelSubtestThenParentFatal(t *testing.T) {
	var wg sync.WaitGroup
	t.Run("x", func(st *testing.T) {
		st.Run("y", func(yt *testing.T) {
			yt.Parallel()
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
		})
		if testing.Short() {
			t.Fatal("short")
		} else {
			wg.Wait()
		}
	})
}
