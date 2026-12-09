package lookalike

import "example.com/application"

// A module whose path merely starts with this one's is outside it: a wrapcheck finding.
func Use() error {
	if err := application.Open(); err != nil {
		return err
	}
	return nil
}
