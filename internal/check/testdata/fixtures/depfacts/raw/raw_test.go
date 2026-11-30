package raw

import "testing"

// TestRawCompareIsZeroForEqual compares a value with itself.
//
// Goal: Compare reports equal values as equal.
func TestRawCompareIsZeroForEqual(t *testing.T) {
	if (Raw{high: 1, low: 2}).Compare(Raw{high: 1, low: 2}) != 0 {
		t.Fatal("equal values compared unequal")
	}
}
