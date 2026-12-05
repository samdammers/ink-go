package ink

import (
	"strings"
	"testing"
)

func TestRunningOutOfContentIsAnError(t *testing.T) {
	story, err := NewStory(`{"inkVersion": 21, "root": ["^Hello", "\n", null]}`)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}

	text, err := story.Continue()
	if text != "Hello\n" {
		t.Errorf("text = %q, want %q", text, "Hello\n")
	}
	if err == nil || !strings.Contains(err.Error(), "ran out of content") {
		t.Errorf("err = %v, want it to say that the story ran out of content", err)
	}
	if story.CanContinue() {
		t.Error("the story should not be able to continue after an error")
	}
}

func TestDoneEndsContentWithoutAnError(t *testing.T) {
	story, err := NewStory(`{"inkVersion": 21, "root": ["^Hello", "\n", "done", null]}`)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}

	text, err := story.Continue()
	if err != nil {
		t.Fatalf("Continue: %v", err)
	}
	if text != "Hello\n" {
		t.Errorf("text = %q, want %q", text, "Hello\n")
	}
	if story.CanContinue() {
		t.Error("the story should have finished")
	}
}

// A once-only choice is not offered again after its content has been read,
// and a fallback choice is followed by itself when no others are left.
func TestOnceOnlyAndFallbackChoices(t *testing.T) {
	// -> loop
	// === loop
	// * Only once -> loop
	// * -> finished
	// === finished
	// Finished. -> END
	story, err := NewStory(`{"inkVersion": 21, "root": [{"->": "loop"}, "done", {
		"loop": [
			"ev", "str", "^Only once", "/str", "/ev", {"*": ".^.c-0", "flg": 20},
			{"*": ".^.c-1", "flg": 24},
			"done",
			{
				"c-0": [{"->": "loop"}, {"#f": 5}],
				"c-1": [{"->": "finished"}, {"#f": 5}],
				"#f": 1
			}
		],
		"finished": ["^Finished.", "\n", "end", {"#f": 1}]
	}]}`)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}

	if text, err := story.ContinueMaximally(); err != nil || text != "" {
		t.Fatalf("first ContinueMaximally = %q, %v; want no text and no error", text, err)
	}

	choices := story.GetCurrentChoices()
	if len(choices) != 1 || choices[0].Text != "Only once" {
		t.Fatalf("choices = %v, want only the visible choice", choices)
	}
	if err := story.ChooseChoiceIndex(0); err != nil {
		t.Fatalf("ChooseChoiceIndex: %v", err)
	}

	// Back at the loop the choice is used up, so the fallback is followed.
	text, err := story.ContinueMaximally()
	if err != nil {
		t.Fatalf("second ContinueMaximally: %v", err)
	}
	if text != "Finished.\n" {
		t.Errorf("text = %q, want %q", text, "Finished.\n")
	}
	if len(story.GetCurrentChoices()) != 0 {
		t.Errorf("no choices should be left, got %v", story.GetCurrentChoices())
	}
}

func TestRandomIsRepeatableForASeed(t *testing.T) {
	// ~ SEED_RANDOM(10)
	// {RANDOM(1, 6)} {RANDOM(1, 6)} {RANDOM(1, 6)} {RANDOM(1, 6)}
	roll := `"ev", 1, 6, "rnd", "out", "/ev"`
	story, err := NewStory(`{"inkVersion": 21, "root": [
		"ev", 10, "srnd", "pop", "/ev",
		` + roll + `, "^ ", ` + roll + `, "^ ", ` + roll + `, "^ ", ` + roll + `, "\n", "end", null]}`)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}

	text, err := story.Continue()
	if err != nil {
		t.Fatalf("Continue: %v", err)
	}
	// The same rolls as the reference runtime gives for this seed
	if text != "4 1 1 5\n" {
		t.Errorf("text = %q, want %q", text, "4 1 1 5\n")
	}
}
