// A function counts as a Wait when it calls Wait on the group, directly,
// through a chain of helpers that wait, inside a literal it calls, inside a
// t.Run body or inside a saved literal it calls when every path to the call
// holds a waiting literal or has already waited (as on a loop's first pass
// before it replaces the literal), including when it then returns a stored
// error or only an error, or loops forever after the Wait.
package fixture

import (
	"sync"
	"testing"
)

// chainWaiter waits through two helpers, declared after the method that calls
// them.
type chainWaiter struct{ wg sync.WaitGroup }

// Start runs the worker.
func (c *chainWaiter) Start() { c.wg.Go(work) }

// Close waits through stop, which waits through join.
func (c *chainWaiter) Close() { c.stop() }

func (c *chainWaiter) stop() { c.join() }

func (c *chainWaiter) join() { c.wg.Wait() }

// literalWaiter waits inside a literal its exported method calls.
type literalWaiter struct{ wg sync.WaitGroup }

// Start runs the worker.
func (l *literalWaiter) Start() { l.wg.Go(work) }

// Close waits inside a called literal.
func (l *literalWaiter) Close() { func() { l.wg.Wait() }() }

// subtestWaiter waits inside a t.Run body of its exported method.
type subtestWaiter struct{ wg sync.WaitGroup }

// Start runs the worker.
func (s *subtestWaiter) Start() { s.wg.Go(work) }

// Close waits inside a subtest that does not call t.Parallel.
func (s *subtestWaiter) Close(t *testing.T) {
	t.Run("close", func(t *testing.T) { s.wg.Wait() })
}

// storedErrorHelperClose waits through a helper, then returns a stored error
// that may be non-nil.
type storedErrorHelperClose struct {
	wg  sync.WaitGroup
	err error
}

// Start runs the worker.
func (s *storedErrorHelperClose) Start() { s.wg.Go(work) }

// Close waits through join and returns the stored error.
func (s *storedErrorHelperClose) Close() error {
	s.join()
	return s.err
}

func (s *storedErrorHelperClose) join() { s.wg.Wait() }

// storedErrorLiteralClose waits inside a called literal, then returns a stored
// error that may be non-nil.
type storedErrorLiteralClose struct {
	wg  sync.WaitGroup
	err error
}

// Start runs the worker.
func (s *storedErrorLiteralClose) Start() { s.wg.Go(work) }

// Close waits inside a called literal and returns the stored error.
func (s *storedErrorLiteralClose) Close() error {
	func() { s.wg.Wait() }()
	return s.err
}

// waitThenSpin waits, then loops forever.
type waitThenSpin struct{ wg sync.WaitGroup }

// Start runs the worker.
func (w *waitThenSpin) Start() { w.wg.Go(work) }

// Run waits for the worker before it loops forever.
func (w *waitThenSpin) Run() {
	w.wg.Wait()
	for {
	}
}

// savedWaitCalled waits inside a saved literal it calls, then returns only an
// error.
type savedWaitCalled struct{ wg sync.WaitGroup }

// Start runs the worker.
func (s *savedWaitCalled) Start() { s.wg.Go(work) }

// Closed waits through the saved literal and reports the group closed.
func (s *savedWaitCalled) Closed() error {
	wait := func() { s.wg.Wait() }
	wait()
	return errClosed
}

var drainPool sync.WaitGroup

// StartDrainPool runs the worker on drainPool.
func StartDrainPool() { drainPool.Go(work) }

// Drain waits in a parallel subtest started on a plain subtest's t, which
// finishes before the plain subtest returns, then fails.
func Drain(t *testing.T) error {
	t.Run("outer", func(t *testing.T) {
		t.Run("inner", func(t *testing.T) {
			t.Parallel()
			drainPool.Wait()
		})
	})
	return errClosed
}

// reassignedWaitCalledInLiteral calls its reassigned literal from a literal
// called where it is written, then returns only an error.
type reassignedWaitCalledInLiteral struct{ wg sync.WaitGroup }

// Start runs the worker.
func (r *reassignedWaitCalledInLiteral) Start() { r.wg.Go(work) }

// Closed waits through the literal last assigned and reports the group
// closed.
func (r *reassignedWaitCalledInLiteral) Closed() error {
	wait := func() {}
	wait = func() { r.wg.Wait() }
	func() { wait() }()
	return errClosed
}

// reassignedWaitDeferredReplace replaces its saved literal only in a deferred
// literal.
type reassignedWaitDeferredReplace struct{ wg sync.WaitGroup }

// Start runs the worker.
func (r *reassignedWaitDeferredReplace) Start() { r.wg.Go(work) }

// Close waits before the deferred replacement runs.
func (r *reassignedWaitDeferredReplace) Close() {
	wait := func() { r.wg.Wait() }
	defer func() { wait = func() {} }()
	wait()
}

// reassignedWaitLoop calls its saved literal on the first pass of a loop and
// replaces it after that call.
type reassignedWaitLoop struct{ wg sync.WaitGroup }

// Start runs the worker.
func (r *reassignedWaitLoop) Start() { r.wg.Go(work) }

// Close waits on the loop's first pass.
func (r *reassignedWaitLoop) Close() {
	wait := func() { r.wg.Wait() }
	for {
		wait()
		wait = func() {}
		if testing.Short() {
			break
		}
	}
}

// reassignedWaitLoopClosed runs the same loop, then returns only an error.
type reassignedWaitLoopClosed struct{ wg sync.WaitGroup }

// Start runs the worker.
func (r *reassignedWaitLoopClosed) Start() { r.wg.Go(work) }

// Closed waits on the loop's first pass and reports the group closed.
func (r *reassignedWaitLoopClosed) Closed() error {
	wait := func() { r.wg.Wait() }
	for {
		wait()
		wait = func() {}
		if testing.Short() {
			break
		}
	}
	return errClosed
}

// savedWaitOnOneBranch waits through a saved literal on one branch and
// directly on the other, then returns only an error.
type savedWaitOnOneBranch struct{ wg sync.WaitGroup }

// Start runs the worker.
func (s *savedWaitOnOneBranch) Start() { s.wg.Go(work) }

// Closed waits on both branches and reports the group closed.
func (s *savedWaitOnOneBranch) Closed(fast bool) error {
	wait := func() {}
	if fast {
		wait = func() { s.wg.Wait() }
	} else {
		s.wg.Wait()
	}
	wait()
	return errClosed
}

// reassignedWaitLoopNested calls its saved literal from a literal called
// where it is written, on the first pass of a loop, then returns only an
// error.
type reassignedWaitLoopNested struct{ wg sync.WaitGroup }

// Start runs the worker.
func (r *reassignedWaitLoopNested) Start() { r.wg.Go(work) }

// Closed waits on the loop's first pass and reports the group closed.
func (r *reassignedWaitLoopNested) Closed() error {
	wait := func() { r.wg.Wait() }
	for {
		func() { wait() }()
		wait = func() {}
		if testing.Short() {
			break
		}
	}
	return errClosed
}
