package span

import "testing"

func TestAt(t *testing.T) {
	if At(1).line != 1 {
		t.Fatal("At keeps its line")
	}
}
