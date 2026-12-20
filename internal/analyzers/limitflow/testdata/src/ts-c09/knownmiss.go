// known-miss: a count passed through a function value is not traced, as for
// TS-S02, so the uncapped argument prints nothing. A count that is a
// parameter of a function nothing calls is never judged either; pool.Idle
// holds that case, since its fact needs an expectation.
package fixture

func throughFunctionValue() {
	run := start
	run(configured)
}
