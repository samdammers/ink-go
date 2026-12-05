package test

import "testing"

// TestGlueSpec is the translation of GlueSpecTest.java.
func TestGlueSpec(t *testing.T) {
	// "- bind text together across multiple lines of text"
	runSpec(t, "simpleGlue", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/glue/simple-glue.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "Some content with glue.", textAt(t, text, 0))
	})

	// "- bind text together across multiple lines of text"
	runSpec(t, "glueWithDivert", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/glue/glue-with-divert.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "We hurried home to Savile Row as fast as we could.", textAt(t, text, 0))
	})

	// "- bind text together across multiple lines of text"
	runSpec(t, "testLeftRightGlueMatching", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/glue/left-right-glue-matching.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		assertEquals(t, "A line.", textAt(t, text, 0))
		assertEquals(t, "Another line.", textAt(t, text, 1))
	})

	// "- bind text together across multiple lines of text"
	runSpec(t, "testBugfix1", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/glue/testbugfix1.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		assertEquals(t, "A", textAt(t, text, 0))
		assertEquals(t, "C", textAt(t, text, 1))
	})

	// "- bind text together across multiple lines of text"
	runSpec(t, "testBugfix2", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/glue/testbugfix2.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		// Assert.assertEquals("A ", text.get(0)); // TODO nextAll is trimming!
		assertEquals(t, "X", textAt(t, text, 1))
	})
}
