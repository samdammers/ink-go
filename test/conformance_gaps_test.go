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
	"TestChoiceSpec/noChoice":                         "produces extra empty lines: Continue does not yet look ahead past a newline as the reference runtime does",
	"TestChoiceSpec/mixedChoice":                      "produces extra empty lines: Continue does not yet look ahead past a newline as the reference runtime does",
	"TestChoiceSpec/varyingChoice":                    "produces extra empty lines: Continue does not yet look ahead past a newline as the reference runtime does",
	"TestChoiceSpec/fallbackChoice":                   "produces extra empty lines: Continue does not yet look ahead past a newline as the reference runtime does",
	"TestChoiceSpec/fallbackChoice2":                  "produces extra empty lines: Continue does not yet look ahead past a newline as the reference runtime does",
	"TestChoiceSpec/labelFlow":                        "produces extra empty lines: Continue does not yet look ahead past a newline as the reference runtime does",
	"TestChoiceSpec/labelFlow2":                       "produces extra empty lines: Continue does not yet look ahead past a newline as the reference runtime does",
	"TestChoiceSpec/labelScope":                       "produces extra empty lines: Continue does not yet look ahead past a newline as the reference runtime does",
	"TestChoiceSpec/divertChoice":                     "produces extra empty lines: Continue does not yet look ahead past a newline as the reference runtime does",
	"TestConditionalSpec/condText1":                   "produces extra empty lines: Continue does not yet look ahead past a newline as the reference runtime does",
	"TestConditionalSpec/condText2":                   "produces extra empty lines: Continue does not yet look ahead past a newline as the reference runtime does",
	"TestConditionalSpec/condOpt1":                    "produces extra empty lines: Continue does not yet look ahead past a newline as the reference runtime does",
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
	"TestGatherSpec/gatherChain":                      "produces extra empty lines: Continue does not yet look ahead past a newline as the reference runtime does",
	"TestGatherSpec/complexFlow1":                     "produces extra empty lines: Continue does not yet look ahead past a newline as the reference runtime does",
	"TestGatherSpec/complexFlow2":                     "produces extra empty lines: Continue does not yet look ahead past a newline as the reference runtime does",
	"TestGlueSpec/simpleGlue":                         "glue does not join text across a Continue yet",
	"TestGlueSpec/glueWithDivert":                     "glue does not join text across a Continue yet",
	"TestListSpec/testMoreListOperations":             "the ListFromInt command is not implemented",
	"TestListSpec/testEmptyListOrigin":                "lists do not keep track of the list definitions they originate from",
	"TestListSpec/testEmptyListOriginAfterAssignment": "lists do not keep track of the list definitions they originate from",
	"TestListSpec/testListRange":                      "LIST_RANGE is not implemented",
	"TestListSpec/testMoreListOperations2":            "LIST_RANGE and LIST_RANDOM are not implemented",
	"TestMisc/issue15":                                "a variable set from game code mid-story does not take effect in the following text",
	"TestThreadSpec/testThread":                       "choices gathered from a thread are missing",
	"TestThreadSpec/testThreadBug":                    "choices gathered from a thread are missing",
	"TestVariableTextSpec/sequence":                   "sequences, cycles and shuffles need the VisitIndex and SequenceShuffleIndex commands",
	"TestVariableTextSpec/cycle":                      "sequences, cycles and shuffles need the VisitIndex and SequenceShuffleIndex commands",
	"TestVariableTextSpec/once":                       "sequences, cycles and shuffles need the VisitIndex and SequenceShuffleIndex commands",
	"TestVariableTextSpec/emptyElements":              "sequences, cycles and shuffles need the VisitIndex and SequenceShuffleIndex commands",
	"TestVariableTextSpec/listInChoice":               "produces extra empty lines: Continue does not yet look ahead past a newline as the reference runtime does",
}
