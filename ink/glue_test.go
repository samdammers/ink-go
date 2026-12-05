package ink

import (
	"testing"
)

func TestGlueBehavior(t *testing.T) {
	// Setup
	mainContent := NewContainer()
	s := &Story{
		MainContent: mainContent,
	}
	s.state = NewStoryState(s)

	// Ensure CurrentFlow is initialized
	if s.state.CurrentFlow == nil {
		s.state.CurrentFlow = &Flow{
			OutputStream: []RuntimeObject{},
			Name:         "DEFAULT_FLOW",
			CallStack:    NewCallStack(s.MainContent),
		}
	}

	// Case 1: [Newline, Glue] -> "" (Preceding/Backward Glue)
	// Add "A", "\n", Glue, "B"
	s.state.PushToOutputStream(NewStringValue("A"))
	s.state.PushToOutputStream(NewStringValue("\n"))
	s.state.PushToOutputStream(NewGlue())
	s.state.PushToOutputStream(NewStringValue("B"))

	output := s.CurrentText()
	if output != "AB" {
		t.Errorf("Case 1 (Backward Glue) Failed. Expected 'AB', got '%s'", output)
	}

	// Case 2: [Glue, Newline] -> "" (Following/Forward Glue)
	// Reset
	s.state.CurrentFlow.OutputStream = []RuntimeObject{}
	s.state.PushToOutputStream(NewStringValue("C"))
	s.state.PushToOutputStream(NewGlue())
	s.state.PushToOutputStream(NewStringValue("\n"))
	s.state.PushToOutputStream(NewStringValue("D"))

	output = s.CurrentText()
	if output != "CD" {
		t.Errorf("Case 2 (Forward Glue) Failed. Expected 'CD', got '%s'", output)
	}

	// Case 3: [Newline, Space, Glue] -> glue removes the newline and the
	// whitespace that follows it, as the reference runtimes do
	// (StoryState.trimNewlinesFromOutputStream).
	s.state.CurrentFlow.OutputStream = []RuntimeObject{}
	s.state.PushToOutputStream(NewStringValue("E"))
	s.state.PushToOutputStream(NewStringValue("\n"))
	s.state.PushToOutputStream(NewStringValue(" ")) // Inline whitespace
	s.state.PushToOutputStream(NewGlue())
	s.state.PushToOutputStream(NewStringValue("F"))

	output = s.CurrentText()
	if output != "EF" {
		t.Errorf("Case 3 (Whitespace after newline) Failed. Expected 'EF', got '%s'", output)
	}
}
