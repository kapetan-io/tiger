package ledger

import "testing"

func TestName(t *testing.T) {
	if Name("x") != "x" {
		t.Fatal("a Name converts back to its string")
	}
}
