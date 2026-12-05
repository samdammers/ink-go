package test

import "testing"

// TestChoiceSpec is the translation of ChoiceSpecTest.java.
func TestChoiceSpec(t *testing.T) {
	runSpec(t, "noChoice", func(t *testing.T) {
		text, errors := runStory(t, "testdata/choices/no-choice-text.ink.json", nil)

		assertEquals(t, 0, len(errors))
		assertEquals(t, "Hello world!\nHello back!\n", joinText(text))
	})

	runSpec(t, "one", func(t *testing.T) {
		text, errors := runStory(t, "testdata/choices/one.ink.json", nil)

		assertEquals(t, 0, len(errors))
		assertEquals(t, "Hello world!\nHello back!\nHello back!\n", joinText(text))
	})

	runSpec(t, "multiChoice", func(t *testing.T) {
		text, errors := runStory(t, "testdata/choices/multi-choice.ink.json", []int{0})

		assertEquals(t, 0, len(errors))
		assertEquals(t, "Hello, world!\nHello back!\nGoodbye\nHello back!\nNice to hear from you\n", joinText(text))

		// Select second choice
		// The Java test passes the same errors list to both runs, so the
		// second count covers the errors of both.
		text, moreErrors := runStory(t, "testdata/choices/multi-choice.ink.json", []int{1})
		errors = append(errors, moreErrors...)

		assertEquals(t, 0, len(errors))
		assertEquals(t, "Hello, world!\nHello back!\nGoodbye\nGoodbye\nSee you later\n", joinText(text))
	})

	// "- demarcate end of text for parent container"
	runSpec(t, "singleChoice1", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/choices/single-choice.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		assertEquals(t, 1, len(text))
		assertEquals(t, "Hello, world!", textAt(t, text, 0))
	})

	// "- continue processing with the choice text when a choice is selected"
	runSpec(t, "singleChoice2", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/choices/single-choice.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)

		assertEquals(t, 2, len(text))
		assertEquals(t, "Hello back!", textAt(t, text, 0))
		assertEquals(t, "Nice to hear from you", textAt(t, text, 1))
	})

	// "- be suppressed in the text flow using the [] syntax"
	runSpec(t, "suppressChoice", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/choices/suppress-choice.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, "Hello back!", choiceAt(t, story, 0).Text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)

		assertEquals(t, 1, len(text))
		assertEquals(t, "Nice to hear from you.", textAt(t, text, 0))
	})

	// "- be suppressed in the text flow using the [] syntax"
	runSpec(t, "mixedChoice", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/choices/mixed-choice.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, "Hello back!", choiceAt(t, story, 0).Text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))

		assertEquals(t, "Hello right back to you!", textAt(t, text, 0))
		assertEquals(t, "Nice to hear from you.", textAt(t, text, 1))
	})

	// "- disappear when used if they are a once-only choice"
	runSpec(t, "varyingChoice", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/choices/varying-choice.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 2, len(story.GetCurrentChoices()))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(story.GetCurrentChoices()))

		assertEquals(t, "The man with the briefcase?", choiceAt(t, story, 0).Text)
	})

	// "- not disappear when used if they are a sticky choices"
	runSpec(t, "stickyChoice", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/choices/sticky-choice.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 2, len(story.GetCurrentChoices()))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 2, len(story.GetCurrentChoices()))
	})

	// "- not be shown if it is a fallback choice and there are non-fallback
	// choices available"
	runSpec(t, "fallbackChoice", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/choices/fallback-choice.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 2, len(story.GetCurrentChoices()))
	})

	// "- not be shown if it is a fallback choice and there are non-fallback
	// choices available"
	runSpec(t, "fallbackChoice2", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/choices/fallback-choice.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 2, len(story.GetCurrentChoices()))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)

		assertEquals(t, true, isEnded(story))
	})

	// "- not be visible if their conditions evaluate to 0"
	runSpec(t, "conditionalChoice", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/choices/conditional-choice.ink.json")
		story := newStory(t, json)

		t.Log(story.BuildStringOfHierarchy())

		nextAll(t, story, &text)

		assertEquals(t, 4, len(story.GetCurrentChoices()))
	})

	// "- handle labels on choices and evaluate in expressions (example 1)"
	runSpec(t, "labelFlow", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/choices/label-flow.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 2, len(story.GetCurrentChoices()))
		assertEquals(t, "'Having a nice day?'", choiceAt(t, story, 0).Text)
	})

	// "- handle labels on choices and evaluate in expressions (example 2)"
	runSpec(t, "labelFlow2", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/choices/label-flow.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 1)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 2, len(story.GetCurrentChoices()))
		assertEquals(t, "Shove him aside", choiceAt(t, story, 1).Text)
	})

	// "- allow label references out of scope using the full path id"
	runSpec(t, "labelScope", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/choices/label-scope.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(story.GetCurrentChoices()))
		assertEquals(t, "Found gatherpoint", choiceAt(t, story, 0).Text)
	})

	// "- fail label references that are out of scope"
	//
	// NOTE: Label is found in ref. impl. and in blade-ink. It must fail?
	runSpec(t, "labelScopeError", func(t *testing.T) {
		// The Java test only compiles the story; everything that would run it
		// is commented out upstream. Loading the precompiled fixture is the
		// closest equivalent, so the story is deliberately not constructed.
		//
		// List<String> text = new ArrayList<String>();
		//
		_ = readInkJSON(t, "testdata/choices/label-scope-error.ink.json")
		// Story story = new Story(json);
		//
		// try {
		// TestUtils.nextAll(story, text);
		// story.chooseChoiceIndex(0);
		// Assert.fail();
		// } catch (Exception e) {
		//
		// }
	})

	// "- be used up if they are once-only and a divert goes through them"
	runSpec(t, "divertChoice", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/choices/divert-choice.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 2, len(story.GetCurrentChoices()))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		assertEquals(t, "You pull a face, and the soldier comes at you! You shove the guard to one side, but he comes back swinging.", textAt(t, text, 0))

		assertEquals(t, 1, len(story.GetCurrentChoices()))
		assertEquals(t, "Grapple and fight", choiceAt(t, story, 0).Text)
	})
}
