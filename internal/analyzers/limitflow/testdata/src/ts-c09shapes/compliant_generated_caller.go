package fixture

// A hand-written write of a length to a field only a generated goroutine
// loop reads changes no verdict.
func generatedFieldCaller(requests []string) {
	g := &generatedCell{producers: len(requests)}
	g.run()
}
