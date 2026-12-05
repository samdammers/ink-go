package test

import (
	"math/rand"
	"os"
	"strings"
	"testing"

	"github.com/samdammers/ink-go/ink"
)

// Shared helpers for the conformance suite (conformance_*_test.go).
//
// The suite is a mechanical translation of the blade-ink Java conformance
// tests (com.bladecoder.ink.runtime.test). Each Java test class maps to one
// top-level Go test and each @Test method to one subtest carrying the Java
// method name. The Java tests compile "inkfiles/<area>/<name>.ink" with the
// Java compiler; the Go tests load the precompiled
// "testdata/<area>/<name>.ink.json" sitting next to the same source.
//
// This file ports TestUtils.java (runStory, nextAll, joinText, isEnded) and
// adds the small amount of glue needed because Go calls return errors where
// the Java calls throw.

// ---------------------------------------------------------------------------
// Port of TestUtils.java
// ---------------------------------------------------------------------------

// utf8BOM is the UTF-8 byte order mark some compiled fixtures start with.
const utf8BOM = "\xef\xbb\xbf"

// readInkJSON stands in for TestUtils.readFileAsString + Compiler.compile (and
// TestUtils.compileInkFile): it returns the compiled story JSON for a fixture.
// A leading UTF-8 BOM is stripped.
func readInkJSON(t *testing.T, filename string) string {
	t.Helper()

	content, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("reading fixture %s: %v", filename, err)
	}

	return strings.TrimPrefix(string(content), utf8BOM)
}

// newStory is Java's `new Story(json)`. The Java constructor throws on a bad
// story, so a construction error aborts the test.
func newStory(t *testing.T, json string) *ink.Story {
	t.Helper()

	story, err := ink.NewStory(json)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}

	return story
}

// runStory ports TestUtils.runStory. It plays the story from the given fixture
// to the end, answering each set of choices with the next entry of choiceList.
// When choiceList is nil or exhausted a random choice is picked, as in Java.
//
// It returns the text (every line from Continue, and every offered choice text
// followed by "\n") and the errors that were collected.
//
// Java's Continue() throws a StoryException when the story has errors and no
// error handler is set, which aborts the Java helper. Go's Continue() returns
// the text plus a non-nil error instead, so that case is recorded in errors
// and the run stops there. The story's own error list is preferred; the
// returned error is only recorded when the story reports no errors itself, so
// one failure is never counted twice.
func runStory(t *testing.T, filename string, choiceList []int) (text, errors []string) {
	t.Helper()

	// 1) Load story
	story := newStory(t, readInkJSON(t, filename))

	choiceListIndex := 0

	for story.CanContinue() || len(story.GetCurrentChoices()) > 0 {
		// 2) Game content, line by line
		for story.CanContinue() {
			line, err := story.Continue()
			t.Logf("%q", line)
			text = append(text, line)

			if err != nil {
				reported := false
				if story.HasError() {
					for _, errorMsg := range story.GetCurrentErrors() {
						t.Log(errorMsg)
						errors = append(errors, errorMsg)
						reported = true
					}
				}
				if !reported {
					t.Log(err)
					errors = append(errors, err.Error())
				}

				return text, errors
			}
		}

		if story.HasError() {
			for _, errorMsg := range story.GetCurrentErrors() {
				t.Log(errorMsg)
				errors = append(errors, errorMsg)
			}
		}

		// 3) Display story.currentChoices list, allow player to choose one
		if choices := story.GetCurrentChoices(); len(choices) > 0 {
			for _, c := range choices {
				t.Log(c.Text)
				text = append(text, c.Text+"\n")
			}

			if choiceList == nil || choiceListIndex >= len(choiceList) {
				chooseChoiceIndex(t, story, rand.Intn(len(choices)))
			} else {
				chooseChoiceIndex(t, story, choiceList[choiceListIndex])
				choiceListIndex++
			}
		}
	}

	return text, errors
}

// joinText ports TestUtils.joinText: plain concatenation, no separator.
func joinText(text []string) string {
	var sb strings.Builder

	for _, s := range text {
		sb.WriteString(s)
	}

	return sb.String()
}

// isEnded ports TestUtils.isEnded.
func isEnded(story *ink.Story) bool {
	return !story.CanContinue() && len(story.GetCurrentChoices()) == 0
}

// nextAll ports TestUtils.nextAll: it continues the story while it can,
// appending every non-blank line, trimmed, to text. Like the Java helper it
// fails the test when the story reports errors afterwards. A non-nil error
// from Continue (a thrown exception in Java) aborts the test.
func nextAll(t *testing.T, story *ink.Story, text *[]string) {
	t.Helper()

	for story.CanContinue() {
		line, err := story.Continue()
		t.Logf("%q", line)
		if err != nil {
			t.Fatalf("Continue: %v", err)
		}

		if trimmed := javaTrim(line); trimmed != "" {
			*text = append(*text, trimmed)
		}
	}

	if story.HasError() {
		t.Fatal(joinText(story.GetCurrentErrors()))
	}
}

// javaTrim is java.lang.String.trim(): it strips leading and trailing
// characters up to and including U+0020, which is not the same set as
// strings.TrimSpace.
func javaTrim(s string) string {
	return strings.TrimFunc(s, func(r rune) bool { return r <= ' ' })
}

// ---------------------------------------------------------------------------
// Assertions (JUnit Assert.* equivalents on plain testing)
// ---------------------------------------------------------------------------

// assertEquals is Assert.assertEquals(expected, actual). It reports with
// Errorf; the accessors below (textAt, choiceAt) are the ones that stop the
// test when carrying on would index out of range.
func assertEquals[T comparable](t *testing.T, expected, actual T) {
	t.Helper()

	if expected != actual {
		t.Errorf("expected %#v, got %#v", expected, actual)
	}
}

// textAt is Java's text.get(index). An out-of-range index (an
// IndexOutOfBoundsException in Java) aborts the test instead of panicking.
func textAt(t *testing.T, text []string, index int) string {
	t.Helper()

	if index < 0 || index >= len(text) {
		t.Fatalf("text.get(%d): index out of range, text has %d lines: %#v", index, len(text), text)
	}

	return text[index]
}

// choiceAt is Java's story.getCurrentChoices().get(index). An out-of-range
// index aborts the test instead of panicking.
func choiceAt(t *testing.T, story *ink.Story, index int) *ink.Choice {
	t.Helper()

	choices := story.GetCurrentChoices()
	if index < 0 || index >= len(choices) {
		t.Fatalf("getCurrentChoices().get(%d): index out of range, story has %d choices", index, len(choices))
	}

	return choices[index]
}

// ---------------------------------------------------------------------------
// Story calls that throw in Java and return an error in Go. None of the
// translated tests expects these to fail, so a non-nil error aborts the test.
// ---------------------------------------------------------------------------

// continueStory is Java's story.Continue().
func continueStory(t *testing.T, story *ink.Story) string {
	t.Helper()

	line, err := story.Continue()
	if err != nil {
		t.Fatalf("Continue: %v (text so far %q)", err, line)
	}

	return line
}

// continueMaximally is Java's story.continueMaximally().
func continueMaximally(t *testing.T, story *ink.Story) string {
	t.Helper()

	text, err := story.ContinueMaximally()
	if err != nil {
		t.Fatalf("ContinueMaximally: %v (text so far %q)", err, text)
	}

	return text
}

// chooseChoiceIndex is Java's story.chooseChoiceIndex(index).
func chooseChoiceIndex(t *testing.T, story *ink.Story, index int) {
	t.Helper()

	if err := story.ChooseChoiceIndex(index); err != nil {
		t.Fatalf("ChooseChoiceIndex(%d): %v", index, err)
	}
}

// choosePathString is Java's story.choosePathString(path).
func choosePathString(t *testing.T, story *ink.Story, path string) {
	t.Helper()

	if err := story.ChoosePathString(path); err != nil {
		t.Fatalf("ChoosePathString(%q): %v", path, err)
	}
}

// stateToJSON is Java's story.getState().toJson().
func stateToJSON(t *testing.T, story *ink.Story) string {
	t.Helper()

	saved, err := story.State().ToJSON()
	if err != nil {
		t.Fatalf("State().ToJSON: %v", err)
	}

	return saved
}

// stateLoadJSON is Java's story.getState().loadJson(json).
func stateLoadJSON(t *testing.T, story *ink.Story, json string) {
	t.Helper()

	if err := story.State().LoadJSON(json); err != nil {
		t.Fatalf("State().LoadJSON: %v", err)
	}
}

// setVariable is Java's story.getVariablesState().set(name, value) where the
// test expects the assignment to succeed.
func setVariable(t *testing.T, story *ink.Story, name string, value any) {
	t.Helper()

	if err := story.GetVariablesState().Set(name, value); err != nil {
		t.Fatalf("GetVariablesState().Set(%q, %#v): %v", name, value, err)
	}
}

// getGlobalTags is Java's story.getGlobalTags().
func getGlobalTags(t *testing.T, story *ink.Story) []string {
	t.Helper()

	tags, err := story.GetGlobalTags()
	if err != nil {
		t.Fatalf("GetGlobalTags: %v", err)
	}

	return tags
}

// tagsForContentAtPath is Java's story.tagsForContentAtPath(path).
func tagsForContentAtPath(t *testing.T, story *ink.Story, path string) []string {
	t.Helper()

	tags, err := story.TagsForContentAtPath(path)
	if err != nil {
		t.Fatalf("TagsForContentAtPath(%q): %v", path, err)
	}

	return tags
}

// assertArrayEquals is Assert.assertArrayEquals(expected, list.toArray()).
func assertArrayEquals(t *testing.T, expected, actual []string) {
	t.Helper()

	if len(expected) != len(actual) {
		t.Errorf("array lengths differ: expected %#v, got %#v", expected, actual)
		return
	}

	for i := range expected {
		if expected[i] != actual[i] {
			t.Errorf("arrays first differ at element %d: expected %#v, got %#v", i, expected, actual)
			return
		}
	}
}

// switchFlow is Java's story.switchFlow(name).
func switchFlow(t *testing.T, story *ink.Story, name string) {
	t.Helper()

	if err := story.SwitchFlow(name); err != nil {
		t.Fatalf("SwitchFlow(%q): %v", name, err)
	}
}
