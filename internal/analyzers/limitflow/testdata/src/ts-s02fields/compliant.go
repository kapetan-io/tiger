package fixture // want package:`\[ts-s02fields.fieldMin.max\]`

const fieldMinMax = 16

var fieldMinRaw int

type fieldMin struct {
	max int
}

// Under TS-S02 the bounded operand of a min with fewer parameters behind it is
// the one demanded, so the field, clamped where it is written, carries the
// bound and the argument passed for n needs none.
func (s *fieldMin) Loop(n int) {
	for i := 0; i < min(n, s.max); i++ {
		_ = i
	}
}

func fieldMinCaller(s *fieldMin) {
	s.Loop(fieldMinRaw)
}

func fieldMinSet(s *fieldMin) {
	s.max = min(fieldMinRaw, fieldMinMax)
}
