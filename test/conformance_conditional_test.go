package test

import "testing"

// TestConditionalSpec is the translation of ConditionalSpecTest.java.
func TestConditionalSpec(t *testing.T) {
	// "- evaluate the statements if the condition evaluates to true"
	runSpec(t, "ifTrue", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/iftrue.ink.json")
		story := newStory(t, json)

		t.Log(story.BuildStringOfHierarchy())

		nextAll(t, story, &text)

		assertEquals(t, 1, len(text))
		assertEquals(t, "The value is 1.", textAt(t, text, 0))
	})

	// "- not evaluate the statement if the condition evaluates to false"
	runSpec(t, "ifFalse", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/iffalse.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		assertEquals(t, 1, len(text))
		assertEquals(t, "The value is 3.", textAt(t, text, 0))
	})

	// "- evaluate an else statement if it exists and no other condition evaluates
	// to true"
	runSpec(t, "ifElse", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/ifelse.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		assertEquals(t, 1, len(text))
		assertEquals(t, "The value is 1.", textAt(t, text, 0))
	})

	// "- evaluate an extended else statement if it exists and no other condition
	// evaluates to true"
	runSpec(t, "ifElseExt", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/ifelse-ext.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		assertEquals(t, 1, len(text))
		assertEquals(t, "The value is -1.", textAt(t, text, 0))
	})

	// "- evaluate an extended else statement with text and divert at the end"
	runSpec(t, "ifElseExtText1", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/ifelse-ext-text1.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		assertEquals(t, 1, len(text))
		assertEquals(t, "This is text 1.", textAt(t, text, 0))

		assertEquals(t, 1, len(story.GetCurrentChoices()))
		chooseChoiceIndex(t, story, 0)
		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		assertEquals(t, "This is the end.", textAt(t, text, 1))
	})

	// "- evaluate an extended else statement with text and divert at the end"
	runSpec(t, "ifElseExtText2", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/ifelse-ext-text2.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		assertEquals(t, 1, len(text))
		assertEquals(t, "This is text 2.", textAt(t, text, 0))

		assertEquals(t, 1, len(story.GetCurrentChoices()))
		chooseChoiceIndex(t, story, 0)
		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		assertEquals(t, "This is the end.", textAt(t, text, 1))
	})

	// "- evaluate an extended else statement with text and divert at the end"
	runSpec(t, "ifElseExtText3", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/ifelse-ext-text3.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		assertEquals(t, 1, len(text))
		assertEquals(t, "This is text 3.", textAt(t, text, 0))

		assertEquals(t, 1, len(story.GetCurrentChoices()))
		chooseChoiceIndex(t, story, 0)
		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		assertEquals(t, "This is the end.", textAt(t, text, 1))
	})

	// "- work with conditional content which is not only logic (example 1)"
	runSpec(t, "condText1", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/condtext.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 3, len(text))
		assertEquals(t, "I stared at Monsieur Fogg. \"But surely you are not serious?\" I demanded.", textAt(t, text, 1))
	})

	// "- work with conditional content which is not only logic (example 2)"
	runSpec(t, "condText2", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/condtext.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 1)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		assertEquals(t, "I stared at Monsieur Fogg. \"But there must be a reason for this trip,\" I observed.", textAt(t, text, 0))
	})

	// "- work with options as conditional content (example 1)"
	runSpec(t, "condOpt1", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/condopt.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(story.GetCurrentChoices()))
	})

	// "- work with options as conditional content (example 2)"
	runSpec(t, "condOpt2", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/condopt.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 1)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 2, len(story.GetCurrentChoices()))
	})

	// "- go through the alternatives and stick on last when the keyword is
	// stopping"
	runSpec(t, "stopping", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/stopping.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "I entered the casino.", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "I entered the casino again.", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "Once more, I went inside.", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "Once more, I went inside.", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)
	})

	// "- show each in turn and then cycle when the keyword is cycle"
	runSpec(t, "cycle", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/cycle.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "I held my breath.", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "I waited impatiently.", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "I paused.", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "I held my breath.", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)
	})

	// "- show each, once, in turn, until all have been shown when the keyword is
	// once"
	runSpec(t, "once", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/once.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "Would my luck hold?", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "Could I win the hand?", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 0, len(text))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 0, len(text))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 0, len(text))
	})

	// "- show one at random when the keyword is shuffle"
	runSpec(t, "shuffle", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/shuffle.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))

		// No check of the result, as that is random
	})

	runSpec(t, "shuffleStopping", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/shuffle_stopping.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "final", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "final", textAt(t, text, 0))
	})

	runSpec(t, "shuffleOnce", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/shuffle_once.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 0, len(text))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 0, len(text))
	})

	// "- show multiple lines of texts from multiline list blocks"
	runSpec(t, "multiline", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/multiline.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "At the table, I drew a card. Ace of Hearts.", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		assertEquals(t, "I drew a card. 2 of Diamonds.", textAt(t, text, 0))
		assertEquals(t, "\"Should I hit you again,\" the croupier asks.", textAt(t, text, 1))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		assertEquals(t, "I drew a card. King of Spades.", textAt(t, text, 0))
		assertEquals(t, "\"You lose,\" he crowed.", textAt(t, text, 1))
	})

	// "- allow for embedded diverts"
	runSpec(t, "multilineDivert", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/multiline-divert.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "At the table, I drew a card. Ace of Hearts.", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		assertEquals(t, "I drew a card. 2 of Diamonds.", textAt(t, text, 0))
		assertEquals(t, "\"Should I hit you again,\" the croupier asks.", textAt(t, text, 1))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		assertEquals(t, "I drew a card. King of Spades.", textAt(t, text, 0))
		assertEquals(t, "\"You lose,\" he crowed.", textAt(t, text, 1))
	})

	// "- allow for embedded choices"
	runSpec(t, "multilineChoice", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/conditional/multiline-choice.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "At the table, I drew a card. Ace of Hearts.", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 2, len(story.GetCurrentChoices()))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "I left the table.", textAt(t, text, 0))
	})
}
