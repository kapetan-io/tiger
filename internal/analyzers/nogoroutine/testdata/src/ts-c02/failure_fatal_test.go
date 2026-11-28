// A t.Fatal on one path does not excuse the other paths: a start that no path
// waits on is still reported. A helper that fails the test is a call that
// returns, so the path goes on past it, and a subtest that fails ends only the
// subtest, so t.Run returns and its parent goes on without waiting. A start in
// a deferred or t.Cleanup literal runs after the t.Fatal, so that t.Fatal
// excuses nothing, even when the t.Fatal sits in a literal the test calls. A
// t.Fatal in a literal that a t.Run or b.Run body calls fails only the
// subtest, so the parent goes on without waiting. A start in a literal held by
// a local runs where the local is called, so a Wait before that call, or a
// deferred or other indirect call, leaves it unwaited. A start two called
// literals deep, or in a literal a t.Run or b.Run body calls, is an expected
// false positive (ENG-1060).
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

// TestStartInNestedCalledLiteralThenFatal is an expected false positive
// (ENG-1060): both literals run at once on the test's goroutine, so the
// t.Fatal ends the test, but only one called literal around the start is read
// as written in place.
func TestStartInNestedCalledLiteralThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	func() {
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

// TestSubtestStartInCalledLiteralThenFatal is an expected false positive
// (ENG-1060): the literal runs at once on the subtest's goroutine, so the
// t.Fatal ends the subtest, but a called literal around the start is read as
// written in place only in the function being checked, not in a t.Run body.
func TestSubtestStartInCalledLiteralThenFatal(t *testing.T) {
	t.Run("x", func(t *testing.T) {
		var wg sync.WaitGroup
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

// TestSavedStartCalledInsideCalledLiteralThenFatal is an expected false
// positive (ENG-1060): both literals run at once on the test's goroutine,
// but a saved literal called only inside another literal is not read as
// written in place.
func TestSavedStartCalledInsideCalledLiteralThenFatal(t *testing.T) {
	var wg sync.WaitGroup
	start := func() {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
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

// BenchmarkSubStartInCalledLiteralThenFatal is an expected false positive
// (ENG-1060): the literal runs at once on the sub-benchmark's goroutine, so
// the b.Fatal ends it, but a called literal around the start is read as
// written in place only in the function being checked, not in a b.Run body.
func BenchmarkSubStartInCalledLiteralThenFatal(b *testing.B) {
	b.Run("x", func(b *testing.B) {
		var wg sync.WaitGroup
		func() {
			wg.Go(work) // want `TS-C02: this Go call starts a goroutine, but no Wait on the group is reached`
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
