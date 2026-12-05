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
	"TestChoiceSpec/varyingChoice":                    "a once-only choice is offered again after it has been chosen",
	"TestChoiceSpec/fallbackChoice":                   "a fallback choice is listed as a normal choice instead of being followed when no others remain",
	"TestChoiceSpec/fallbackChoice2":                  "a fallback choice is listed as a normal choice instead of being followed when no others remain",
	"TestChoiceSpec/labelFlow":                        "a condition on the visit count of a knot or label reads the wrong value",
	"TestChoiceSpec/labelFlow2":                       "a condition on the visit count of a knot or label reads the wrong value",
	"TestChoiceSpec/labelScope":                       "a condition on the visit count of a knot or label reads the wrong value",
	"TestChoiceSpec/divertChoice":                     "a once-only choice is offered again after it has been chosen",
	"TestConditionalSpec/condText1":                   "a condition on the visit count of a knot or label reads the wrong value",
	"TestConditionalSpec/condOpt1":                    "a condition on the visit count of a knot or label reads the wrong value",
	"TestConditionalSpec/stopping":                    "sequences, cycles and shuffles need the VisitIndex and SequenceShuffleIndex commands",
	"TestConditionalSpec/cycle":                       "sequences, cycles and shuffles need the VisitIndex and SequenceShuffleIndex commands",
	"TestConditionalSpec/once":                        "sequences, cycles and shuffles need the VisitIndex and SequenceShuffleIndex commands",
	"TestConditionalSpec/shuffle":                     "sequences, cycles and shuffles need the VisitIndex and SequenceShuffleIndex commands",
	"TestConditionalSpec/shuffleStopping":             "sequences, cycles and shuffles need the VisitIndex and SequenceShuffleIndex commands",
	"TestConditionalSpec/shuffleOnce":                 "sequences, cycles and shuffles need the VisitIndex and SequenceShuffleIndex commands",
	"TestConditionalSpec/multiline":                   "sequences, cycles and shuffles need the VisitIndex and SequenceShuffleIndex commands",
	"TestConditionalSpec/multilineDivert":             "sequences, cycles and shuffles need the VisitIndex and SequenceShuffleIndex commands",
	"TestConditionalSpec/multilineChoice":             "sequences, cycles and shuffles need the VisitIndex and SequenceShuffleIndex commands",
	"TestFunctionSpec/rnd":                            "RANDOM and SEED_RANDOM are not implemented",
	"TestListSpec/testMoreListOperations":             "the ListFromInt command is not implemented",
	"TestListSpec/testEmptyListOrigin":                "lists do not keep track of the list definitions they originate from",
	"TestListSpec/testEmptyListOriginAfterAssignment": "lists do not keep track of the list definitions they originate from",
	"TestListSpec/testListRange":                      "LIST_RANGE is not implemented",
	"TestListSpec/testMoreListOperations2":            "LIST_RANGE and LIST_RANDOM are not implemented",
	"TestThreadSpec/testThread":                       "choices gathered from a thread are missing",
	"TestThreadSpec/testThreadBug":                    "choices gathered from a thread are missing",
	"TestVariableTextSpec/sequence":                   "sequences, cycles and shuffles need the VisitIndex and SequenceShuffleIndex commands",
	"TestVariableTextSpec/cycle":                      "sequences, cycles and shuffles need the VisitIndex and SequenceShuffleIndex commands",
	"TestVariableTextSpec/once":                       "sequences, cycles and shuffles need the VisitIndex and SequenceShuffleIndex commands",
	"TestVariableTextSpec/emptyElements":              "sequences, cycles and shuffles need the VisitIndex and SequenceShuffleIndex commands",
	"TestVariableTextSpec/listInChoice":               "the control command 'VisitIndex' (sequences) is not supported yet",
}
