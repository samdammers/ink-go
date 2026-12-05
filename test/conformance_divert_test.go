package test

import "testing"

// TestDivertSpec is the translation of DivertSpec.java.
func TestDivertSpec(t *testing.T) {
	// "- divert text from one knot/stitch to another"
	runSpec(t, "simpleDivert", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/divert/simple-divert.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		assertEquals(t, 2, len(text))
		assertEquals(t, "We arrived into London at 9.45pm exactly.", textAt(t, text, 0))
		assertEquals(t, "We hurried home to Savile Row as fast as we could.", textAt(t, text, 1))
	})

	// "- divert from one line of text to new content invisibly"
	runSpec(t, "invisibleDivert", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/divert/invisible-divert.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		assertEquals(t, 1, len(text))
		assertEquals(t, "We hurried home to Savile Row as fast as we could.", textAt(t, text, 0))
	})

	// "- branch directly from choices"
	runSpec(t, "divertOnChoice", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/divert/divert-on-choice.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)

		assertEquals(t, 1, len(text))
		assertEquals(t, "You open the gate, and step out onto the path.", textAt(t, text, 0))
	})

	// "- be usable to branch and join text seamlessly (example 1)"
	runSpec(t, "complexBranching1", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/divert/complex-branching.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)

		assertEquals(t, 2, len(text))
		assertEquals(t, "\"There is not a moment to lose!\" I declared.", textAt(t, text, 0))
		assertEquals(t, "We hurried home to Savile Row as fast as we could.", textAt(t, text, 1))
	})

	// "- be usable to branch and join text seamlessly (example 2)"
	runSpec(t, "complexBranching2", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/divert/complex-branching.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 1)

		text = text[:0]
		nextAll(t, story, &text)

		assertEquals(t, 3, len(text))
		assertEquals(t, "\"Monsieur, let us savour this moment!\" I declared.", textAt(t, text, 0)) //nolint:misspell // expected story text, British spelling
		assertEquals(t, "My master clouted me firmly around the head and dragged me out of the door.", textAt(t, text, 1))
		assertEquals(t, "He insisted that we hurried home to Savile Row as fast as we could.", textAt(t, text, 2))
	})
}
