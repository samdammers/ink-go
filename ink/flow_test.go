package ink

import (
	"reflect"
	"testing"
)

// VAR visits = 0
// -> DONE
// === one
// ~ visits = visits + 1
// One, line 1
// One, line 2
// -> DONE
// === two
// ~ visits = visits + 1
// Two, line 1
// -> DONE
const flowStoryJSON = `{"inkVersion": 21, "root": ["done", {
	"one": ["ev", {"VAR?": "visits"}, 1, "+", {"VAR=": "visits", "re": true}, "/ev",
		"^One, line 1", "\n", "^One, line 2", "\n", "done", {"#f": 1}],
	"two": ["ev", {"VAR?": "visits"}, 1, "+", {"VAR=": "visits", "re": true}, "/ev",
		"^Two, line 1", "\n", "done", {"#f": 1}],
	"global decl": ["ev", 0, {"VAR=": "visits"}, "/ev", "end", null]
}]}`

func continueOrFail(t *testing.T, story *Story) string {
	t.Helper()
	text, err := story.Continue()
	if err != nil {
		t.Fatalf("Continue: %v", err)
	}
	return text
}

func TestFlowsKeepTheirOwnPlace(t *testing.T) {
	story, err := NewStory(flowStoryJSON)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}
	if got := story.CurrentFlowName(); got != "DEFAULT_FLOW" {
		t.Errorf("a story starts in flow %q, want DEFAULT_FLOW", got)
	}

	if err := story.SwitchFlow("first"); err != nil {
		t.Fatalf("SwitchFlow: %v", err)
	}
	if err := story.ChoosePathString("one"); err != nil {
		t.Fatalf("ChoosePathString: %v", err)
	}
	if got := continueOrFail(t, story); got != "One, line 1\n" {
		t.Errorf("first flow: %q", got)
	}

	if err := story.SwitchFlow("second"); err != nil {
		t.Fatalf("SwitchFlow: %v", err)
	}
	if err := story.ChoosePathString("two"); err != nil {
		t.Fatalf("ChoosePathString: %v", err)
	}
	if got := continueOrFail(t, story); got != "Two, line 1\n" {
		t.Errorf("second flow: %q", got)
	}

	if got, want := story.AliveFlowNames(), []string{"first", "second"}; !reflect.DeepEqual(got, want) {
		t.Errorf("alive flows = %v, want %v", got, want)
	}

	// The first flow carries on from where it was, and its text is still there
	if err := story.SwitchFlow("first"); err != nil {
		t.Fatalf("SwitchFlow: %v", err)
	}
	if got := story.CurrentText(); got != "One, line 1\n" {
		t.Errorf("text of the first flow after switching back = %q", got)
	}
	if got := continueOrFail(t, story); got != "One, line 2\n" {
		t.Errorf("first flow, second line: %q", got)
	}

	// Variables are shared between flows
	if got := story.GetVariablesState().Get("visits"); got != 2 {
		t.Errorf("visits = %v, want 2", got)
	}
}

func TestRemoveFlow(t *testing.T) {
	story, err := NewStory(flowStoryJSON)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}

	if err := story.RemoveFlow("DEFAULT_FLOW"); err == nil {
		t.Error("removing the default flow should be an error")
	}

	if err := story.SwitchFlow("side"); err != nil {
		t.Fatalf("SwitchFlow: %v", err)
	}
	if err := story.RemoveFlow("side"); err != nil {
		t.Fatalf("RemoveFlow: %v", err)
	}
	if got := story.CurrentFlowName(); got != "DEFAULT_FLOW" {
		t.Errorf("after removing the current flow the story is in %q, want DEFAULT_FLOW", got)
	}
	if got := story.AliveFlowNames(); len(got) != 0 {
		t.Errorf("alive flows = %v, want none", got)
	}
}

func TestResetState(t *testing.T) {
	story, err := NewStory(flowStoryJSON)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}

	if err := story.SwitchFlow("side"); err != nil {
		t.Fatalf("SwitchFlow: %v", err)
	}
	if err := story.ChoosePathString("one"); err != nil {
		t.Fatalf("ChoosePathString: %v", err)
	}
	continueOrFail(t, story)

	if err := story.ResetState(); err != nil {
		t.Fatalf("ResetState: %v", err)
	}
	if got := story.GetVariablesState().Get("visits"); got != 0 {
		t.Errorf("visits after reset = %v, want 0", got)
	}
	if got := story.CurrentFlowName(); got != "DEFAULT_FLOW" {
		t.Errorf("flow after reset = %q, want DEFAULT_FLOW", got)
	}
	if got := story.AliveFlowNames(); len(got) != 0 {
		t.Errorf("alive flows after reset = %v, want none", got)
	}
}

// Temporary variables live on the call stack, which belongs to the flow.
// After loading a saved state the variables have to use the restored one.
func TestTemporaryVariablesSurviveSaveAndLoad(t *testing.T) {
	// ~ temp x = 5
	// Before
	// {x}
	const storyJSON = `{"inkVersion": 21, "root": [
		"ev", 5, "/ev", {"temp=": "x"}, "^Before", "\n",
		"ev", {"VAR?": "x"}, "out", "/ev", "\n", "end", null]}`

	story, err := NewStory(storyJSON)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}
	continueOrFail(t, story)
	saved, err := story.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
	}

	loaded, err := NewStory(storyJSON)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}
	if err := loaded.LoadState(saved); err != nil {
		t.Fatalf("LoadState: %v", err)
	}
	if got := continueOrFail(t, loaded); got != "5\n" {
		t.Errorf("after loading, the line that prints the temporary variable is %q, want %q", got, "5\n")
	}
}
