package ink

import (
	"reflect"
	"strings"
	"testing"
)

// VAR x = 1
// Before
// After
// === function double(n)
// ~ return n * 2
// === function greet(name)
// Hello {name}
// === function nothing()
// ~ x = 5
const functionStoryJSON = `{"inkVersion": 21, "root": ["^Before", "\n", "^After", "\n", "end", {
	"double": [{"temp=": "n"}, "ev", {"VAR?": "n"}, 2, "*", "/ev", "~ret", null],
	"greet": [{"temp=": "name"}, "^Hello ", "ev", {"VAR?": "name"}, "out", "/ev", "\n", null],
	"nothing": ["ev", 5, "/ev", {"VAR=": "x", "re": true}, null],
	"global decl": ["ev", 1, {"VAR=": "x"}, "/ev", "end", null]
}]}`

func TestEvaluateFunction(t *testing.T) {
	story, err := NewStory(functionStoryJSON)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}
	if got := continueOrFail(t, story); got != "Before\n" {
		t.Fatalf("first line = %q", got)
	}

	result, err := story.EvaluateFunction("double", 21)
	if err != nil {
		t.Fatalf("EvaluateFunction(double): %v", err)
	}
	if result != 42 {
		t.Errorf("double(21) = %#v, want 42", result)
	}

	result, text, err := story.EvaluateFunctionWithText("greet", "world")
	if err != nil {
		t.Fatalf("EvaluateFunctionWithText(greet): %v", err)
	}
	if result != nil || text != "Hello world\n" {
		t.Errorf("greet(world) = %#v with text %q, want nil with %q", result, text, "Hello world\n")
	}

	result, err = story.EvaluateFunction("nothing")
	if err != nil {
		t.Fatalf("EvaluateFunction(nothing): %v", err)
	}
	if result != nil {
		t.Errorf("a function that returns nothing gave %#v, want nil", result)
	}
	if got := story.GetVariablesState().Get("x"); got != 5 {
		t.Errorf("x = %v, want 5: the function sets it", got)
	}

	// The story itself is where it was
	if got := story.CurrentText(); got != "Before\n" {
		t.Errorf("text after evaluating functions = %q, want %q", got, "Before\n")
	}
	if got := continueOrFail(t, story); got != "After\n" {
		t.Errorf("next line = %q, want %q", got, "After\n")
	}
}

func TestEvaluateFunctionErrors(t *testing.T) {
	story, err := NewStory(functionStoryJSON)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}

	if !story.HasFunction("double") || story.HasFunction("missing") {
		t.Error("HasFunction should find double and not missing")
	}
	if _, err := story.EvaluateFunction("missing"); err == nil {
		t.Error("a function that doesn't exist should be an error")
	}
	if _, err := story.EvaluateFunction("  "); err == nil {
		t.Error("an empty function name should be an error")
	}
	if _, err := story.EvaluateFunction("double", struct{}{}); err == nil {
		t.Error("an argument that ink has no type for should be an error")
	}
}

// VAR x = 1
// ~ x = 2
// ~ x = 3
// Line
func TestVariableObserver(t *testing.T) {
	story, err := NewStory(`{"inkVersion": 21, "root": [
		"ev", 2, "/ev", {"VAR=": "x", "re": true},
		"ev", 3, "/ev", {"VAR=": "x", "re": true},
		"^Line", "\n", "end",
		{"global decl": ["ev", 1, {"VAR=": "x"}, "/ev", "end", null]}]}`)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}

	if err := story.ObserveVariable("undeclared", func(string, any) {}); err == nil {
		t.Error("observing a variable that isn't declared should be an error")
	}

	var seen []any
	if err := story.ObserveVariable("x", func(name string, value any) {
		if name != "x" {
			t.Errorf("observer called for %q", name)
		}
		seen = append(seen, value)
	}); err != nil {
		t.Fatalf("ObserveVariable: %v", err)
	}

	continueOrFail(t, story)
	if want := []any{3}; !reflect.DeepEqual(seen, want) {
		t.Errorf("after Continue the observer saw %v, want %v: one call with the latest value", seen, want)
	}

	// A change from game code is reported at once
	if err := story.GetVariablesState().Set("x", 10); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if want := []any{3, 10}; !reflect.DeepEqual(seen, want) {
		t.Errorf("after Set the observer saw %v, want %v", seen, want)
	}

	story.RemoveVariableObservers("x")
	if err := story.GetVariablesState().Set("x", 11); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if len(seen) != 2 {
		t.Errorf("a removed observer was called: %v", seen)
	}
}

// EXTERNAL beep()
// Line one
// ~ beep()
// Line two
const externalStoryJSON = `{"inkVersion": 21, "root": [
	"^Line one", "\n", "ev", {"x()": "beep", "exArgs": 0}, "pop", "/ev", "^Line two", "\n", "end",
	{"beep": ["^(beep)", "\n", null]}]}`

func TestLookaheadUnsafeExternalFunctionIsNotCalledEarly(t *testing.T) {
	story, err := NewStory(externalStoryJSON)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}
	calls := 0
	err = story.BindExternalFunctionGeneral("beep", func([]any) (any, error) {
		calls++
		return nil, nil
	}, false)
	if err != nil {
		t.Fatalf("BindExternalFunctionGeneral: %v", err)
	}

	if got := continueOrFail(t, story); got != "Line one\n" {
		t.Errorf("first line = %q", got)
	}
	if calls != 0 {
		t.Errorf("the function was called %d times before its line was reached, want 0", calls)
	}

	if got := continueOrFail(t, story); got != "Line two\n" {
		t.Errorf("second line = %q", got)
	}
	if calls != 1 {
		t.Errorf("the function was called %d times, want 1", calls)
	}
}

func TestExternalFunctionFallback(t *testing.T) {
	story, err := NewStory(externalStoryJSON)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}

	// Not bound, and fallbacks are off by default
	_, err = story.ContinueMaximally()
	if err == nil || !strings.Contains(err.Error(), "has not been bound") {
		t.Errorf("err = %v, want it to say that the function has not been bound", err)
	}

	story, err = NewStory(externalStoryJSON)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}
	story.SetAllowExternalFunctionFallbacks(true)
	text, err := story.ContinueMaximally()
	if err != nil {
		t.Fatalf("ContinueMaximally: %v", err)
	}
	// The ink function stands in. Whitespace at the end of what a function
	// prints is trimmed, so its text runs on into the next line.
	if want := "Line one\n(beep)Line two\n"; text != want {
		t.Errorf("text = %q, want %q", text, want)
	}
}

func TestExternalFunctionValues(t *testing.T) {
	// {check(7, 1.5, "s", true)}
	story, err := NewStory(`{"inkVersion": 21, "root": [
		"ev", 7, 1.5, "str", "^s", "/str", true, {"x()": "check", "exArgs": 4}, "out", "/ev", "\n", "end", null]}`)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}
	err = story.BindExternalFunction("check", func(args []any) (any, error) {
		if want := []any{7, 1.5, "s", true}; !reflect.DeepEqual(args, want) {
			t.Errorf("arguments = %#v, want %#v", args, want)
		}
		return true, nil
	})
	if err != nil {
		t.Fatalf("BindExternalFunction: %v", err)
	}

	if got := continueOrFail(t, story); got != "true\n" {
		t.Errorf("text = %q, want %q: a bool comes back as a bool", got, "true\n")
	}
}

func TestVisitCountAtPathString(t *testing.T) {
	// -> knot
	// === knot
	// Text
	story, err := NewStory(`{"inkVersion": 21, "root": [{"->": "knot"}, "done", {
		"knot": ["^Text", "\n", "end", {"#f": 1}]}]}`)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}

	if count, err := story.State().VisitCountAtPathString("knot"); err != nil || count != 0 {
		t.Errorf("before running: count = %d, err = %v; want 0", count, err)
	}
	continueOrFail(t, story)
	if count, err := story.State().VisitCountAtPathString("knot"); err != nil || count != 1 {
		t.Errorf("after running: count = %d, err = %v; want 1", count, err)
	}
	if _, err := story.State().VisitCountAtPathString("nowhere"); err == nil {
		t.Error("a path that doesn't exist should be an error")
	}
}
