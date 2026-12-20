// A hand-written caller of a goroutine loop in a generated file passes a
// length and prints nothing: the generated loop passes today, so its caller
// gains no finding.
package fixture

func generatedCaller(requests []string) {
	generatedPool(len(requests))
}
