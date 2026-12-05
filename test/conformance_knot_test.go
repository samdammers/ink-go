package test

import "testing"

// TestKnotSpec is the translation of KnotSpecTest.java.
func TestKnotSpec(t *testing.T) {
	// "A single line of plain text in an ink file"
	runSpec(t, "testSingleLine", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/knot/single-line.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "Hello, world!", textAt(t, text, 0))
	})

	// "Multiple lines of plain text in an ink file"
	runSpec(t, "testMultiLine", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/knot/multi-line.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 3, len(text))
		assertEquals(t, "Hello, world!", textAt(t, text, 0))
		assertEquals(t, "Hello?", textAt(t, text, 1))
		assertEquals(t, "Hello, are you there?", textAt(t, text, 2))
	})

	// "- strip empty lines of output"
	runSpec(t, "stripEmptyLines", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/knot/strip-empty-lines.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 3, len(text))
		assertEquals(t, "Hello, world!", textAt(t, text, 0))
		assertEquals(t, "Hello?", textAt(t, text, 1))
		assertEquals(t, "Hello, are you there?", textAt(t, text, 2))
	})

	// "- handle string parameters in a divert"
	runSpec(t, "paramStrings", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/knot/param-strings.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 2)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "\"I accuse myself!\" Poirot declared.", textAt(t, text, 0))
	})

	// "- handle passing integer as parameters in a divert"
	runSpec(t, "paramInts", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/knot/param-ints.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 1)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "You give 2 dollars.", textAt(t, text, 0))
	})

	// "- handle passing floats as parameters in a divert"
	//
	// FIXME: INKLECATE BUG?
	runSpec(t, "paramFloats", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/knot/param-floats.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 1)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "You give 2.5 dollars.", textAt(t, text, 0))
	})

	// "- handle passing variables as parameters in a divert"
	runSpec(t, "paramVars", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/knot/param-vars.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 1)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "You give 2 dollars.", textAt(t, text, 0))
	})

	// "- handle passing multiple values as parameters in a divert"
	runSpec(t, "paramMulti", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/knot/param-multi.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "You give 1 or 2 dollars. Hmm.", textAt(t, text, 0))
	})

	// "- should support recursive calls with parameters on a knot"
	runSpec(t, "paramRecurse", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/knot/param-recurse.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		assertEquals(t, "\"The result is 120!\" you announce.", textAt(t, text, 0))
	})
}
