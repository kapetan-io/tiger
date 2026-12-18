package fixture

import (
	"fmt"
	"net/http"
)

type doer interface {
	Do(req *http.Request) (*http.Response, error)
}

type fetcher struct{ client doer }

// known-miss: a method of an interface this module declares may be
// implemented by a type from outside the module, here *http.Client, and
// then this wrap is the error's only capture. So a wrap of an error from
// such a method is silent, even when a type of this module implements it.
func (f *fetcher) fetch(req *http.Request) error {
	if _, err := f.client.Do(req); err != nil {
		return fmt.Errorf("fetch: %w", err)
	}
	return nil
}

func fetchDefault(req *http.Request) error {
	return (&fetcher{client: http.DefaultClient}).fetch(req)
}

// known-miss: the same interface method is as unproven when it is called
// through a method value or a method expression.
func (f *fetcher) fetchMethodValue(req *http.Request) error {
	do := f.client.Do
	if _, err := do(req); err != nil {
		return fmt.Errorf("fetch: %w", err)
	}
	return nil
}

func (f *fetcher) fetchMethodExpression(req *http.Request) error {
	if _, err := doer.Do(f.client, req); err != nil {
		return fmt.Errorf("fetch: %w", err)
	}
	return nil
}

type embedsDoer struct{ doer }

func fetchPromoted(e embedsDoer, req *http.Request) error {
	if _, err := e.Do(req); err != nil {
		return fmt.Errorf("fetch: %w", err)
	}
	return nil
}

func fetchTypeParameter[T doer](client T, req *http.Request) error {
	do := client.Do
	if _, err := do(req); err != nil {
		return fmt.Errorf("fetch: %w", err)
	}
	return nil
}
