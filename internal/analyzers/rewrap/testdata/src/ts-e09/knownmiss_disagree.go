package fixture

import (
	"os"
	"strconv"

	"github.com/kapetan-io/errors"
)

// known-miss: err holds a module error on one path and an outside error on
// the other. The wrap is the outside error's capture, so rewrap stays silent
// though it is also a second wrap of the module error.
func wrapOriginsDisagree(raw string, strict bool) error {
	var err error
	if strict {
		err = validate(raw)
	} else {
		_, err = strconv.Atoi(raw)
	}
	if err != nil {
		return errors.Errorf("count: %w", err)
	}
	return nil
}

// known-miss: one wrap takes a module error and an outside error. It is the
// outside error's capture, so rewrap stays silent.
func wrapTwoErrors(raw, path string) error {
	_, statErr := os.Stat(path)
	if err := validate(raw); err != nil {
		return errors.Errorf("count %v: %w", err, statErr)
	}
	return statErr
}
