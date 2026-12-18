package fixture

import "github.com/kapetan-io/errors"

// known-miss: a wrap inside a function literal reads the enclosing
// function's variable, whose assignments rewrap does not follow from inside
// the literal.
func wrapInDeferredFuncLiteral(key string) (err error) {
	defer func() {
		if err != nil {
			err = errors.Errorf("checking: %w", err)
		}
	}()
	return validate(key)
}
