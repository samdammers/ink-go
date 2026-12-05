package ink

import (
	"reflect"
	"testing"
)

func TestListOriginNames(t *testing.T) {
	list := NewList()
	if got := list.OriginNames(); got != nil {
		t.Errorf("a new list has origin names %v, want none", got)
	}

	list.SetInitialOriginNames([]string{"colors"})
	if got := list.OriginNames(); !reflect.DeepEqual(got, []string{"colors"}) {
		t.Errorf("empty list origin names = %v, want [colors]", got)
	}

	// Once the list has items, they say where it comes from
	list.Add(NewListItem("sizes", "small"), 1)
	list.Add(NewListItem("sizes", "large"), 3)
	list.Add(NewListItem("shapes", "round"), 2)
	if got := list.OriginNames(); !reflect.DeepEqual(got, []string{"sizes", "shapes"}) {
		t.Errorf("origin names = %v, want [sizes shapes]", got)
	}
}

func TestEmptyListKeepsOriginsWhenAssigned(t *testing.T) {
	old := NewList()
	old.Add(NewListItem("colors", "red"), 1)

	empty := NewListValue(NewList())
	retainListOriginsForAssignment(NewListValue(old), empty)
	if got := empty.Value.OriginNames(); !reflect.DeepEqual(got, []string{"colors"}) {
		t.Errorf("origin names after assignment = %v, want [colors]", got)
	}

	// A list with items is left alone
	other := NewList()
	other.Add(NewListItem("sizes", "small"), 1)
	retainListOriginsForAssignment(NewListValue(old), NewListValue(other))
	if got := other.OriginNames(); !reflect.DeepEqual(got, []string{"sizes"}) {
		t.Errorf("origin names of a non-empty list = %v, want [sizes]", got)
	}
}

// LIST colors = red, green, blue
// VAR picked = ()
// {LIST_ALL(picked)}       an empty list still knows its definition
// {colors(2)}             list item from a number
// {LIST_RANGE(LIST_ALL(picked), 2, 3)}
// ~ temp t = red
// ~ t = blue               re-assigning a temp must not create a global
// {t}
func TestListCommands(t *testing.T) {
	story, err := NewStory(`{"inkVersion": 21, "root": [
		"ev", {"VAR?": "picked"}, "LIST_ALL", "out", "/ev", "\n",
		"ev", "^colors", 2, "listInt", "out", "/ev", "\n",
		"ev", {"VAR?": "picked"}, "LIST_ALL", 2, 3, "range", "out", "/ev", "\n",
		"ev", {"VAR?": "red"}, "/ev", {"temp=": "t"},
		"ev", {"VAR?": "blue"}, "/ev", {"VAR=": "t", "re": true},
		"ev", {"VAR?": "t"}, "out", "/ev", "\n",
		"end",
		{"global decl": ["ev", {"list": {}, "origins": ["colors"]}, {"VAR=": "picked"}, "/ev", "end", null]}
	], "listDefs": {"colors": {"red": 1, "green": 2, "blue": 3}}}`)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}

	text, err := story.ContinueMaximally()
	if err != nil {
		t.Fatalf("ContinueMaximally: %v", err)
	}
	want := "red, green, blue\ngreen\ngreen, blue\nblue\n"
	if text != want {
		t.Errorf("text = %q, want %q", text, want)
	}
	if story.GetVariablesState().Get("t") != nil {
		t.Error("re-assigning the temporary variable created a global")
	}
}

func TestListRandomIsRepeatableForASeed(t *testing.T) {
	newSeededStory := func() *Story {
		story, err := NewStory(`{"inkVersion": 21, "root": [
			"ev", 10, "srnd", "pop", "/ev",
			"ev", {"list": {"colors.red": 1, "colors.green": 2, "colors.blue": 3}}, "lrnd", "out", "/ev", "\n",
			"end", null], "listDefs": {"colors": {"red": 1, "green": 2, "blue": 3}}}`)
		if err != nil {
			t.Fatalf("NewStory: %v", err)
		}
		return story
	}

	first, err := newSeededStory().Continue()
	if err != nil {
		t.Fatalf("Continue: %v", err)
	}
	second, err := newSeededStory().Continue()
	if err != nil {
		t.Fatalf("Continue: %v", err)
	}
	if first != second {
		t.Errorf("the same seed picked %q and then %q", first, second)
	}
	if first != "red\n" && first != "green\n" && first != "blue\n" {
		t.Errorf("picked %q, want one of the colors", first)
	}
}
