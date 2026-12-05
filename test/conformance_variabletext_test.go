package test

import "testing"

// TestVariableTextSpec is the translation of VariableTextSpecTest.java.
func TestVariableTextSpec(t *testing.T) {
	// "- step through each element and repeat the final element"
	runSpec(t, "sequence", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/variabletext/sequence.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The radio hissed into life. \"Three!\"", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The radio hissed into life. \"Two!\"", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The radio hissed into life. \"One!\"", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The radio hissed into life. There was the white noise racket of an explosion.", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The radio hissed into life. There was the white noise racket of an explosion.", textAt(t, text, 0))
	})

	// "- cycle through the element repeatedly"
	runSpec(t, "cycle", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/variabletext/cycle.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The radio hissed into life. \"Three!\"", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The radio hissed into life. \"Two!\"", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The radio hissed into life. \"One!\"", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The radio hissed into life. \"Three!\"", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The radio hissed into life. \"Two!\"", textAt(t, text, 0))
	})

	// "- step through each element and return no text once the list is exhausted"
	runSpec(t, "once", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/variabletext/once.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The radio hissed into life. \"Three!\"", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The radio hissed into life. \"Two!\"", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The radio hissed into life. \"One!\"", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The radio hissed into life.", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The radio hissed into life.", textAt(t, text, 0))
	})

	// "- allow for empty text elements in the list"
	runSpec(t, "emptyElements", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/variabletext/empty-elements.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The radio hissed into life.", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The radio hissed into life.", textAt(t, text, 0))
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The radio hissed into life. \"One!\"", textAt(t, text, 0))
	})

	// "- be usable in a choice test"
	runSpec(t, "listInChoice", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/variabletext/list-in-choice.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, "\"Hello, Master!\"", choiceAt(t, story, 0).Text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, "\"Hello, Monsieur!\"", choiceAt(t, story, 0).Text)
		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, "\"Hello, you!\"", choiceAt(t, story, 0).Text)
	})

	// "- return the text string in the sequence if the condition is a valid value"
	//
	// FIXME: "Value evaluated lists" not supported in C# ref. engine.
	runSpec(t, "one", func(t *testing.T) {
		t.Skip("no compiled fixture: variabletext/one.ink")

		// The Java test only compiles the story; everything that would run it
		// is commented out upstream.
		//
		// List<String> text = new ArrayList<String>();
		//
		_ = readInkJSON(t, "testdata/variabletext/one.ink.json")
		// Story story = new Story(json);
		//
		// TestUtils.nextAll(story, text);
		// Assert.assertEquals(1, text.size());
		// Assert.assertEquals("We needed to find one apple.", text.get(0));
	})

	// "- return the text string in the sequence if the condition is a valid value"
	// FIXME: "Value evaluated lists" not supported in C# ref. engine.
	runSpec(t, "minusOne", func(t *testing.T) {
		t.Skip("no compiled fixture: variabletext/minus-one.ink")

		// The Java test only compiles the story; everything that would run it
		// is commented out upstream.
		//
		// List<String> text = new ArrayList<String>();
		//
		_ = readInkJSON(t, "testdata/variabletext/minus-one.ink.json")
		// Story story = new Story(json);
		//
		// TestUtils.nextAll(story, text);
		// Assert.assertEquals(1, text.size());
		// Assert.assertEquals("We needed to find nothing.", text.get(0));
	})

	// "- return the text string in the sequence if the condition is a valid value"
	// FIXME: "Value evaluated lists" not supported in C# ref. engine.
	runSpec(t, "ten", func(t *testing.T) {
		t.Skip("no compiled fixture: variabletext/ten.ink")

		// The Java test only compiles the story; everything that would run it
		// is commented out upstream.
		//
		// List<String> text = new ArrayList<String>();
		//
		_ = readInkJSON(t, "testdata/variabletext/ten.ink.json")
		// Story story = new Story(json);
		//
		// TestUtils.nextAll(story, text);
		// Assert.assertEquals(1, text.size());
		// Assert.assertEquals("We needed to find many oranges.", text.get(0));
	})
}
