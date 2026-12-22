// A counted loop clears TS-C09 at the start, since limitflow judges its
// count where the count enters, but a go statement in it still starts a
// goroutine nobody owns.
package fixture

func poll(count int) {
	for i := 0; i < count; i++ {
		go notifyOne("tick") // want `TS-C02: this go statement starts a goroutine nobody owns`
	}
}
