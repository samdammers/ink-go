package test

import "testing"

// TestMultiFlowSpec is the translation of MultiFlowSpecTest.java.
func TestMultiFlowSpec(t *testing.T) {
	runSpec(t, "basics", func(t *testing.T) {
		json := readInkJSON(t, "testdata/runtime/multiflow-basics.ink.json")
		story := newStory(t, json)

		switchFlow(t, story, "First")
		choosePathString(t, story, "knot1")
		assertEquals(t, "knot 1 line 1\n", continueStory(t, story))

		switchFlow(t, story, "Second")
		choosePathString(t, story, "knot2")
		assertEquals(t, "knot 2 line 1\n", continueStory(t, story))

		switchFlow(t, story, "First")
		assertEquals(t, "knot 1 line 2\n", continueStory(t, story))

		switchFlow(t, story, "Second")
		assertEquals(t, "knot 2 line 2\n", continueStory(t, story))
	})

	runSpec(t, "testMultiFlowSaveLoadThreads", func(t *testing.T) {
		json := readInkJSON(t, "testdata/runtime/multiflow-saveloadthreads.ink.json")
		story := newStory(t, json)

		// Default flow
		assertEquals(t, "Default line 1\n", continueStory(t, story))

		switchFlow(t, story, "Blue Flow")
		choosePathString(t, story, "blue")
		assertEquals(t, "Hello I'm blue\n", continueStory(t, story))

		switchFlow(t, story, "Red Flow")
		choosePathString(t, story, "red")
		assertEquals(t, "Hello I'm red\n", continueStory(t, story))

		// Test existing state remains after switch (blue)
		switchFlow(t, story, "Blue Flow")
		assertEquals(t, "Hello I'm blue\n", story.CurrentText())
		assertEquals(t, "Thread 1 blue choice", choiceAt(t, story, 0).Text)

		// Test existing state remains after switch (red)
		switchFlow(t, story, "Red Flow")
		assertEquals(t, "Hello I'm red\n", story.CurrentText())
		assertEquals(t, "Thread 1 red choice", choiceAt(t, story, 0).Text)

		// Save/load test
		saved := stateToJSON(t, story)

		// Test choice before reloading state before resetting
		chooseChoiceIndex(t, story, 0)
		assertEquals(t, "Thread 1 red choice\nAfter thread 1 choice (red)\n", continueMaximally(t, story))
		if err := story.ResetState(); err != nil {
			t.Fatalf("ResetState: %v", err)
		}

		// Load to pre-choice: still red, choose second choice
		stateLoadJSON(t, story, saved)

		chooseChoiceIndex(t, story, 1)
		assertEquals(t, "Thread 2 red choice\nAfter thread 2 choice (red)\n", continueMaximally(t, story))

		// Load: switch to blue, choose 1
		stateLoadJSON(t, story, saved)
		switchFlow(t, story, "Blue Flow")
		chooseChoiceIndex(t, story, 0)
		assertEquals(t, "Thread 1 blue choice\nAfter thread 1 choice (blue)\n", continueMaximally(t, story))

		// Load: switch to blue, choose 2
		stateLoadJSON(t, story, saved)
		switchFlow(t, story, "Blue Flow")
		chooseChoiceIndex(t, story, 1)
		assertEquals(t, "Thread 2 blue choice\nAfter thread 2 choice (blue)\n", continueMaximally(t, story))

		// Remove active blue flow, should revert back to global flow
		if err := story.RemoveFlow("Blue Flow"); err != nil {
			t.Fatalf("RemoveFlow(%q): %v", "Blue Flow", err)
		}
		assertEquals(t, "Default line 2\n", continueStory(t, story))
	})
}
