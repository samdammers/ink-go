package test

import "testing"

// TestBasicTextSpec is the translation of BasicTextSpecTest.java.
func TestBasicTextSpec(t *testing.T) {
	// The more simple ink file, one line of text.
	runSpec(t, "oneline", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/basictext/oneline.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "Line.", textAt(t, text, 0))
	})

	// Two lines of text.
	runSpec(t, "twolines", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/basictext/twolines.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		assertEquals(t, "Line.", textAt(t, text, 0))
		assertEquals(t, "Other line.", textAt(t, text, 1))
	})
}
