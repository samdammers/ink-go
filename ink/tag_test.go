package ink

import (
	"reflect"
	"testing"
)

// # title: Test
// Hello. # greeting # first line
// World.
func TestTagsOfALine(t *testing.T) {
	story, err := NewStory(`{"inkVersion": 21, "root": [
		"#", "^title: Test", "/#",
		"^Hello. ", "#", "^greeting ", "/#", "#", "^first line", "/#", "\n",
		"^World.", "\n",
		"end", null]}`)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}

	globalTags, err := story.GetGlobalTags()
	if err != nil {
		t.Fatalf("GetGlobalTags: %v", err)
	}
	if !reflect.DeepEqual(globalTags, []string{"title: Test"}) {
		t.Errorf("global tags = %q, want [title: Test]", globalTags)
	}

	text, err := story.Continue()
	if err != nil {
		t.Fatalf("Continue: %v", err)
	}
	if text != "Hello.\n" {
		t.Errorf("text = %q, want %q: the text of a tag is not part of the line", text, "Hello.\n")
	}
	if got, want := story.GetCurrentTags(), []string{"title: Test", "greeting", "first line"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tags = %q, want %q", got, want)
	}

	text, err = story.Continue()
	if err != nil {
		t.Fatalf("Continue: %v", err)
	}
	if text != "World.\n" {
		t.Errorf("text = %q, want %q", text, "World.\n")
	}
	if got := story.GetCurrentTags(); len(got) != 0 {
		t.Errorf("tags = %q, want none: tags belong to one line", got)
	}
}

// Stories from older compilers hold a tag as one object.
func TestLegacyTagObject(t *testing.T) {
	story, err := NewStory(`{"inkVersion": 20, "root": ["^Hello.", {"#": "old tag"}, "\n", "end", null]}`)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}

	if _, err := story.Continue(); err != nil {
		t.Fatalf("Continue: %v", err)
	}
	if got, want := story.GetCurrentTags(), []string{"old tag"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tags = %q, want %q", got, want)
	}
}

func TestTagsForContentAtPathErrors(t *testing.T) {
	story, err := NewStory(`{"inkVersion": 21, "root": ["end", {
		"knot": ["#", "ev", 1, "out", "/ev", "/#", "^Text", "\n", "end", null]
	}]}`)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}

	if _, err := story.TagsForContentAtPath("nowhere"); err == nil {
		t.Error("a path that doesn't exist should be an error")
	}
	if _, err := story.TagsForContentAtPath("knot"); err == nil {
		t.Error("a tag with content that has to be evaluated should be an error")
	}
}
