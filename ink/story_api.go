package ink

import (
	"errors"
	"fmt"
	"strings"
)

// VariableObserver is a function of the game that is told when a global
// variable of the story has a new value. The value is a plain Go value: an
// int, float64, string or bool, or a *List.
type VariableObserver func(variableName string, newValue any)

// ObserveVariable asks for observer to be called whenever the global
// variable changes. While the story runs, the changes are held back until
// Continue is about to return, and each changed variable is reported once
// with its latest value. A change made from game code is reported at once.
//
// It is an error to observe a variable that the story doesn't declare.
func (s *Story) ObserveVariable(variableName string, observer VariableObserver) error {
	if observer == nil {
		return errors.New("cannot observe a variable with a nil observer")
	}
	if !s.state.GetVariablesState().GlobalVariableExistsWithName(variableName) {
		return fmt.Errorf("cannot observe variable '%s' because it wasn't declared in the ink story", variableName)
	}

	if s.variableObservers == nil {
		s.variableObservers = make(map[string][]VariableObserver)
	}
	s.variableObservers[variableName] = append(s.variableObservers[variableName], observer)
	return nil
}

// ObserveVariables is ObserveVariable for several variables at once. If one
// of them isn't declared, none is observed.
func (s *Story) ObserveVariables(variableNames []string, observer VariableObserver) error {
	for _, name := range variableNames {
		if !s.state.GetVariablesState().GlobalVariableExistsWithName(name) {
			return fmt.Errorf("cannot observe variable '%s' because it wasn't declared in the ink story", name)
		}
	}
	for _, name := range variableNames {
		if err := s.ObserveVariable(name, observer); err != nil {
			return err
		}
	}
	return nil
}

// RemoveVariableObservers stops every observer of the variable. With an
// empty name, it stops every observer of every variable.
func (s *Story) RemoveVariableObservers(variableName string) {
	if variableName == "" {
		s.variableObservers = nil
		return
	}
	delete(s.variableObservers, variableName)
}

// variableStateDidChange passes a change of a global variable on to the
// observers of that variable.
func (s *Story) variableStateDidChange(variableName string, newValueObj RuntimeObject) {
	observers := s.variableObservers[variableName]
	if len(observers) == 0 {
		return
	}

	value, ok := newValueObj.(Value)
	if !ok {
		// Not a standard type; there is nothing sensible to hand over
		return
	}
	for _, observer := range observers {
		observer(variableName, value.GetValueObject())
	}
}

// HasFunction reports whether the story has a function (or knot) with the
// given name.
func (s *Story) HasFunction(functionName string) bool {
	return s.knotContainerWithName(functionName) != nil
}

// EvaluateFunction runs an ink function from game code and returns what it
// returned: an int, float64, string or bool, a *List, or nil if it returned
// nothing. The arguments must be of those types too. Any text that the
// function prints is discarded; use EvaluateFunctionWithText to get it.
//
// The story's own position, text and choices are left as they were, so this
// can be called between two calls to Continue.
func (s *Story) EvaluateFunction(functionName string, arguments ...any) (any, error) {
	result, _, err := s.EvaluateFunctionWithText(functionName, arguments...)
	return result, err
}

// EvaluateFunctionWithText is EvaluateFunction, and also returns the text
// that the function printed.
func (s *Story) EvaluateFunctionWithText(functionName string, arguments ...any) (result any, text string, err error) {
	if strings.TrimSpace(functionName) == "" {
		return nil, "", errors.New("function is empty or white space")
	}

	// Get the content that we need to run
	funcContainer := s.knotContainerWithName(functionName)
	if funcContainer == nil {
		return nil, "", fmt.Errorf("function doesn't exist: '%s'", functionName)
	}

	// Snapshot the output stream, and restore it afterwards in case this was
	// called during main story evaluation.
	outputStreamBefore := append([]RuntimeObject(nil), s.state.GetOutputStream()...)
	s.state.ResetOutput()
	defer func() {
		s.state.CurrentFlow.OutputStream = outputStreamBefore
		s.state.OutputStreamDirty = true
	}()

	// State will temporarily replace the callstack in order to evaluate
	if err := s.state.StartFunctionEvaluationFromGame(funcContainer, arguments); err != nil {
		return nil, "", err
	}

	// Evaluate the function, and collect the string output
	var textOutput strings.Builder
	for s.CanContinue() {
		line, err := s.Continue()
		if err != nil {
			return nil, textOutput.String(), err
		}
		textOutput.WriteString(line)
	}

	// Finish evaluation, and see whether anything was produced
	result, err = s.state.CompleteFunctionEvaluationFromGame()
	return result, textOutput.String(), err
}
