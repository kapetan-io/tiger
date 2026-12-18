package rewrap_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/kapetan-io/tiger/internal/analyzers/rewrap"
)

// TestCorpus runs the TS-E09 corpus through the analysistest driver. The
// analyzer is combinatorial (kinds of wrap times origins of the wrapped
// error), which is why it has a package-level corpus.
//
// Goal: a wrap that adds text to an error a function or method of the module
// returned fires TS-E09, as does a bare Wrap of one; returning the error as
// it is, a field-only With(...).Wrap, the first wrap of an outside error and
// errors.Join stay silent; and every origin rewrap cannot prove (one
// knownmiss file per shape) stays silent too.
//
// Why the unproven origins are silent: a wrap of an error from outside the
// module is its capture, so a blocking rule that guessed would report code
// that is correct. The two origins proved beyond a plain module call, an
// error made in the same function and a result variable a deferred function
// literal also assigns, each have compliant cases showing an outside error
// under the same shape is not reported.
func TestCorpus(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), rewrap.Analyzer, "ts-e09")
}
