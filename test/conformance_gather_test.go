package test

import "testing"

// TestGatherSpec is the translation of GatherSpecTest.java.
func TestGatherSpec(t *testing.T) {
	// "- gather the flow back together again"
	runSpec(t, "gatherBasic", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/gather/gather-basic.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 1)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 3, len(text))
		assertEquals(t, "\"Nothing, Monsieur!\" I replied.", textAt(t, text, 0))
		assertEquals(t, "\"Very good, then.\"", textAt(t, text, 1))
		assertEquals(t, "With that Monsieur Fogg left the room.", textAt(t, text, 2))
	})

	// "- form chains of content with multiple gathers"
	runSpec(t, "gatherChain", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/gather/gather-chain.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 3, len(story.GetCurrentChoices()))
		chooseChoiceIndex(t, story, 1)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "I did not pause for breath but kept on running. The road could not be much further! Mackie would have the engine running, and then I'd be safe.", textAt(t, text, 0))
		assertEquals(t, 2, len(story.GetCurrentChoices()))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		assertEquals(t, "I reached the road and looked about. And would you believe it?", textAt(t, text, 0))
		assertEquals(t, "The road was empty. Mackie was nowhere to be seen.", textAt(t, text, 1))
	})

	// "- allow nested options to pop out to a higher level gather"
	runSpec(t, "nestedFlow", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/gather/nested-flow.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 2)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		assertEquals(t, "\"Myself!\"", textAt(t, text, 0))
		assertEquals(t, "Mrs. Christie lowered her manuscript a moment. The rest of the writing group sat, open-mouthed.", textAt(t, text, 1))
	})

	// "- gather the flow back together again from arbitrarily deep options
	runSpec(t, "deepNesting", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/gather/deep-nesting.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		assertEquals(t, "\"...Tell us a tale Captain!\"", textAt(t, text, 0))
		assertEquals(t, "To a man, the crew began to yawn.", textAt(t, text, 1))
	})

	// "- offer a compact way to weave and blend text and options (Example 1)"
	runSpec(t, "complexFlow1", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/gather/complex-flow.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 1)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, "... but I said nothing and we passed the day in silence.", textAt(t, text, 0))
	})

	// "- offer a compact way to weave and blend text and options (Example 2)"
	runSpec(t, "complexFlow2", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/gather/complex-flow.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 3, len(text))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		chooseChoiceIndex(t, story, 1)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		chooseChoiceIndex(t, story, 1)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 3, len(text))
	})
}
