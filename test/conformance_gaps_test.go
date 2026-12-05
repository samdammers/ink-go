package test

import (
	"os"
	"testing"
)

// conformanceAllEnv, when set, runs the specs listed in knownGaps instead of
// skipping them:
//
//	INK_CONFORMANCE_ALL=1 go test ./test/ -run 'Spec|TestMisc'
//
// Use it to see what a known gap currently does and to find entries that can
// be removed.
const conformanceAllEnv = "INK_CONFORMANCE_ALL"

// runSpec runs one translated upstream test as a subtest. Specs that are
// listed in knownGaps are skipped, with the reason, so that the suite shows
// exactly how far the runtime is from the reference implementation without
// failing the build.
func runSpec(t *testing.T, name string, spec func(t *testing.T)) {
	t.Helper()

	t.Run(name, func(t *testing.T) {
		if reason, isGap := knownGaps[t.Name()]; isGap && os.Getenv(conformanceAllEnv) == "" {
			t.Skipf("known gap: %s", reason)
		}

		spec(t)
	})
}

// knownGaps lists the specs that the runtime does not pass yet, with what is
// known about why. An entry must be removed when its spec starts to pass.
var knownGaps = map[string]string{
	"TestListSpec/testMoreListOperations":             "the ListFromInt command is not implemented",
	"TestListSpec/testEmptyListOrigin":                "lists do not keep track of the list definitions they originate from",
	"TestListSpec/testEmptyListOriginAfterAssignment": "lists do not keep track of the list definitions they originate from",
	"TestListSpec/testListRange":                      "LIST_RANGE is not implemented",
	"TestListSpec/testMoreListOperations2":            "LIST_RANGE and LIST_RANDOM are not implemented",
}
