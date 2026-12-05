package test

import "testing"

// TestTagSpec is the translation of TagSpecTest.java.
func TestTagSpec(t *testing.T) {
	// "- basic test for tags"
	runSpec(t, "testTags", func(t *testing.T) {
		json := readInkJSON(t, "testdata/tags/tags.ink.json")
		story := newStory(t, json)

		globalTags := []string{"author: Joe", "title: My Great Story"}
		knotTags := []string{"knot tag"}
		knotTagWhenContinuedTwice := []string{"end of knot tag"}
		stitchTags := []string{"stitch tag"}

		assertArrayEquals(t, globalTags, getGlobalTags(t, story))

		assertEquals(t, "This is the content\n", continueStory(t, story))

		assertArrayEquals(t, globalTags, story.GetCurrentTags())

		assertArrayEquals(t, knotTags, tagsForContentAtPath(t, story, "knot"))
		assertArrayEquals(t, stitchTags, tagsForContentAtPath(t, story, "knot.stitch"))

		choosePathString(t, story, "knot")
		assertEquals(t, "Knot content\n", continueStory(t, story))
		assertArrayEquals(t, knotTags, story.GetCurrentTags())
		assertEquals(t, "", continueStory(t, story))
		assertArrayEquals(t, knotTagWhenContinuedTwice, story.GetCurrentTags())
	})

	runSpec(t, "testTagsInSeq", func(t *testing.T) {
		json := readInkJSON(t, "testdata/tags/tagsInSeq.ink.json")
		story := newStory(t, json)

		assertEquals(t, "A red sequence.\n", continueStory(t, story))
		assertArrayEquals(t, []string{"red"}, story.GetCurrentTags())

		assertEquals(t, "A white sequence.\n", continueStory(t, story))
		assertArrayEquals(t, []string{"white"}, story.GetCurrentTags())
	})

	runSpec(t, "testTagsInChoice", func(t *testing.T) {
		json := readInkJSON(t, "testdata/tags/tagsInChoice.ink.json")
		story := newStory(t, json)

		continueStory(t, story)
		assertEquals(t, 0, len(story.GetCurrentTags()))
		assertEquals(t, 1, len(story.GetCurrentChoices()))
		assertArrayEquals(t, []string{"one", "two"}, choiceAt(t, story, 0).Tags)

		chooseChoiceIndex(t, story, 0)

		assertEquals(t, "one three", continueStory(t, story))
		assertArrayEquals(t, []string{"one", "three"}, story.GetCurrentTags())
	})

	runSpec(t, "testTagsInChoiceDynamicContent", func(t *testing.T) {
		json := readInkJSON(t, "testdata/tags/tagsInChoiceDynamic.ink.json")
		story := newStory(t, json)

		continueStory(t, story)
		assertEquals(t, 0, len(story.GetCurrentTags()))
		assertEquals(t, 3, len(story.GetCurrentChoices()))
		assertArrayEquals(t, []string{"tag Name"}, choiceAt(t, story, 0).Tags)
		assertArrayEquals(t, []string{"tag 1 Name 2 3 4"}, choiceAt(t, story, 1).Tags)
		assertArrayEquals(t, []string{"Name tag 1 2 3 4"}, choiceAt(t, story, 2).Tags)
	})

	runSpec(t, "testTagsDynamicContent", func(t *testing.T) {
		json := readInkJSON(t, "testdata/tags/tagsDynamicContent.ink.json")
		story := newStory(t, json)

		assertEquals(t, "tag\n", continueStory(t, story))
		assertArrayEquals(t, []string{"pic8red.jpg"}, story.GetCurrentTags())
	})

	runSpec(t, "testTagsInLines", func(t *testing.T) {
		json := readInkJSON(t, "testdata/tags/tagsInLines.ink.json")
		story := newStory(t, json)

		assertEquals(t, "í\n", continueStory(t, story))
		assertEquals(t, "a\n", continueStory(t, story))
	})
}
