package test

import "testing"

// TestThreadSpec is the translation of ThreadSpecTest.java.
func TestThreadSpec(t *testing.T) {
	// "- Exception on threads to add additional choices (#5)
	runSpec(t, "testThread", func(t *testing.T) {
		json := readInkJSON(t, "testdata/threads/thread-bug.ink.json")
		story := newStory(t, json)

		assertEquals(t, "Here is some gold. Do you want it?\n", continueMaximally(t, story))

		assertEquals(t, 2, len(story.GetCurrentChoices()))

		assertEquals(t, "No", choiceAt(t, story, 0).Text)
		assertEquals(t, "Yes", choiceAt(t, story, 1).Text)

		chooseChoiceIndex(t, story, 0)

		assertEquals(t, "No\nTry again!\n", continueMaximally(t, story))

		assertEquals(t, 2, len(story.GetCurrentChoices()))

		assertEquals(t, "No", choiceAt(t, story, 0).Text)
		assertEquals(t, "Yes", choiceAt(t, story, 1).Text)

		chooseChoiceIndex(t, story, 1)

		assertEquals(t, "Yes\nYou win!\n", continueMaximally(t, story))
	})

	// "- Exception on threads to add additional choices (#5)
	runSpec(t, "testThreadBug", func(t *testing.T) {
		json := readInkJSON(t, "testdata/threads/thread-bug.ink.json")
		story := newStory(t, json)

		assertEquals(t, "Here is some gold. Do you want it?\n", continueMaximally(t, story))

		assertEquals(t, 2, len(story.GetCurrentChoices()))

		assertEquals(t, "No", choiceAt(t, story, 0).Text)
		assertEquals(t, "Yes", choiceAt(t, story, 1).Text)

		// Convert state to JSON then load it back in
		stateJSON := stateToJSON(t, story)

		story = newStory(t, json)
		stateLoadJSON(t, story, stateJSON)

		// + Works correctly if choiceIdx is 1 ('Yes', defined in the knot)
		// + Throws exception if choiceIdx is 0 ('No', defined in the thread)
		chooseChoiceIndex(t, story, 0)

		assertEquals(t, "No\nTry again!\n", continueMaximally(t, story))

		assertEquals(t, 2, len(story.GetCurrentChoices()))

		assertEquals(t, "No", choiceAt(t, story, 0).Text)
		assertEquals(t, "Yes", choiceAt(t, story, 1).Text)

		chooseChoiceIndex(t, story, 1)

		assertEquals(t, "Yes\nYou win!\n", continueMaximally(t, story))
	})
}
