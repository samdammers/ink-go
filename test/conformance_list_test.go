package test

import "testing"

// TestListSpec is the translation of ListSpecTest.java.
func TestListSpec(t *testing.T) {
	// "- testListBasicOperations"
	runSpec(t, "testListBasicOperations", func(t *testing.T) {
		json := readInkJSON(t, "testdata/lists/basic-operations.ink.json")
		story := newStory(t, json)

		assertEquals(t, "b, d\na, b, c, e\nb, c\nfalse\ntrue\ntrue\n", continueMaximally(t, story))
	})

	// "- TestListMixedItems"
	runSpec(t, "testListMixedItems", func(t *testing.T) {
		json := readInkJSON(t, "testdata/lists/list-mixed-items.ink.json")
		story := newStory(t, json)

		assertEquals(t, "a, y, c\n", continueMaximally(t, story))
	})

	// "- TestMoreListOperations"
	runSpec(t, "testMoreListOperations", func(t *testing.T) {
		json := readInkJSON(t, "testdata/lists/more-list-operations.ink.json")
		story := newStory(t, json)

		assertEquals(t, "1\nl\nn\nl, m\nn\n", continueMaximally(t, story))
	})

	// "- TestEmptyListOrigin"
	runSpec(t, "testEmptyListOrigin", func(t *testing.T) {
		json := readInkJSON(t, "testdata/lists/empty-list-origin.ink.json")
		story := newStory(t, json)

		assertEquals(t, "a, b\n", continueMaximally(t, story))
	})

	// "- TestListSaveLoad"
	runSpec(t, "testListSaveLoad", func(t *testing.T) {
		json := readInkJSON(t, "testdata/lists/list-save-load.ink.json")
		story := newStory(t, json)

		assertEquals(t, "a, x, c\n", continueMaximally(t, story))

		savedState := stateToJSON(t, story)

		// Compile new version of the story
		story = newStory(t, json)

		// Load saved game
		stateLoadJSON(t, story, savedState)

		choosePathString(t, story, "elsewhere")
		// FIXME: This is the test from the C# impl. Is it correct?
		// Assert.assertEquals("a, x, c, z\n", story.continueMaximally());

		assertEquals(t, "z\n", continueMaximally(t, story))
	})

	// "- TestEmptyListOriginAfterAssignment"
	runSpec(t, "testEmptyListOriginAfterAssignment", func(t *testing.T) {
		json := readInkJSON(t, "testdata/lists/empty-list-origin-after-assignment.ink.json")
		story := newStory(t, json)

		assertEquals(t, "a, b, c\n", continueMaximally(t, story))
	})

	runSpec(t, "testListRange", func(t *testing.T) {
		json := readInkJSON(t, "testdata/lists/list-range.ink.json")
		story := newStory(t, json)

		assertEquals(t, "Pound, Pizza, Euro, Pasta, Dollar, Curry, Paella\nEuro, Pasta, Dollar, Curry\nTwo, Three, Four, Five, Six\nPizza, Pasta\n", continueMaximally(t, story))
	})

	runSpec(t, "testBugAddingElement", func(t *testing.T) {
		json := readInkJSON(t, "testdata/lists/bug-adding-element.ink.json")
		story := newStory(t, json)

		s := continueMaximally(t, story)
		assertEquals(t, "", s)

		chooseChoiceIndex(t, story, 0)
		s = continueMaximally(t, story)
		assertEquals(t, "a\n", s)

		chooseChoiceIndex(t, story, 1)
		s = continueMaximally(t, story)
		assertEquals(t, "OK\n", s)
	})

	runSpec(t, "testMoreListOperations2", func(t *testing.T) {
		json := readInkJSON(t, "testdata/lists/more-list-operations2.ink.json")
		story := newStory(t, json)

		assertEquals(t, "a1, b1, c1\na1\na1, b2\ncount:2\nmax:c2\nmin:a1\ntrue\ntrue\nfalse\nempty\na2\na2, b2, c2\nrange:a1, b2\na1\nsubtract:a1, c1\nrandom:a1\nlistinc:b1\n", continueMaximally(t, story))
	})

	runSpec(t, "testListAllBug", func(t *testing.T) {
		json := readInkJSON(t, "testdata/lists/list-all.ink.json")
		story := newStory(t, json)

		assertEquals(t, "A, B\n", continueMaximally(t, story))
	})
}
