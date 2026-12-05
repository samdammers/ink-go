package test

import (
	"strings"
	"testing"
)

// TestMisc is the translation of MiscTest.java.
func TestMisc(t *testing.T) {
	// Issue: https://github.com/bladecoder/blade-ink/issues/15
	runSpec(t, "issue15", func(t *testing.T) {
		json := readInkJSON(t, "testdata/misc/issue15.ink.json")
		story := newStory(t, json)

		assertEquals(t, "This is a test\n", continueStory(t, story))

		for story.CanContinue() {
			// System.out.println(story.buildStringOfHierarchy());
			line := continueStory(t, story)

			if strings.HasPrefix(line, "SET_X:") {
				setVariable(t, story, "x", 100)
			} else {
				assertEquals(t, "X is set\n", line)
			}
		}
	})

	runSpec(t, "escapeHashCompiles", func(t *testing.T) {
		t.Skip("no compiled fixture: misc/escape-hash.ink")

		json := readInkJSON(t, "testdata/misc/escape-hash.ink.json")
		story := newStory(t, json)

		assertEquals(t, "Bug with escape character #\n", continueStory(t, story))
	})
}
