package viaroot

import app "example.com/app"

// An error from the module's root package returned as it is: no finding.
func ViaRoot() error {
	if err := app.Root(); err != nil {
		return err
	}
	return nil
}
