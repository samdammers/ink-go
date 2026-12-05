package test

import "testing"

// TestIncludeSpec is the translation of IncludeSpecTest.java.
func TestIncludeSpec(t *testing.T) {
	runSpec(t, "includeBasic", func(t *testing.T) {
		t.Skip("no compiled fixture: include/main.ink")

		// The Java test compiles include/main.ink with a file handler that
		// resolves its INCLUDE of include/included_file.ink, giving one story.
		// A compiled main.ink.json would already contain the included content.
		var text []string

		json := readInkJSON(t, "testdata/include/main.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 2, len(text))
		assertEquals(t, "This is included.", textAt(t, text, 0))
		assertEquals(t, "This is main.", textAt(t, text, 1))
	})
}
