package fixture

import "github.com/kapetan-io/errors"

// known-miss: an error received from a channel was sent by some other
// function, so it has no provable origin.
func wrapChannelReceive(key string) error {
	results := make(chan error, 1)
	results <- validate(key)
	return errors.Errorf("result: %w", <-results)
}
