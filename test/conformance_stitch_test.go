package test

import "testing"

// TestStitchSpec is the translation of StitchSpecTest.java.
func TestStitchSpec(t *testing.T) {
	// "- be automatically started with if there is no content in a knot"
	runSpec(t, "autoStitch", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/stitch/auto-stitch.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "I settled my master.", textAt(t, text, 0))
	})

	// "- be automatically diverted to if there is no other content in a knot"
	runSpec(t, "autoStitch2", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/stitch/auto-stitch.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 1)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "I settled my master.", textAt(t, text, 0))
	})

	// "- not be diverted to if the knot has content"
	runSpec(t, "manualStitch", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/stitch/manual-stitch.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "How shall we travel?", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 1)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "I put myself in third.", textAt(t, text, 0))
	})

	// "- be usable locally without the full name"
	runSpec(t, "manualStitch2", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/stitch/manual-stitch.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "How shall we travel?", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "I settled my master.", textAt(t, text, 0))
	})
}
