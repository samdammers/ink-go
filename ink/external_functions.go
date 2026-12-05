package ink

import (
	"fmt"
)

// externalFunctionDef is a function of the game that the story can call.
type externalFunctionDef struct {
	function ExternalFunction
	// lookaheadSafe says that the function may be called while the story is
	// looking ahead past the end of a line. See BindExternalFunctionGeneral.
	lookaheadSafe bool
}

// BindExternalFunction binds a Go function to an EXTERNAL function declared
// in the story. The function receives its arguments as plain Go values (int,
// float64, string, bool or *List) and may return one of those, or nil.
//
// The function may be called a little before the line of text that leads up
// to it has been returned by Continue. If that matters, because the function
// does something the player sees or hears, bind it with
// BindExternalFunctionGeneral instead.
func (s *Story) BindExternalFunction(name string, f ExternalFunction) error {
	return s.BindExternalFunctionGeneral(name, f, true)
}

// BindExternalFunctionGeneral binds a Go function to an EXTERNAL function
// declared in the story, saying whether it is safe to call while looking
// ahead.
//
// To know that a line of text is finished, the story has to run a little
// past its line break, in case the next piece of content is glue. A function
// that is lookahead-safe may be called during that, and so can run before
// Continue has returned the line before it; if the story then goes back to
// the line break, the function is called again. A function that is not
// lookahead-safe is never called early: reaching it ends the line. The price
// is that glue after such a function can't join the lines.
func (s *Story) BindExternalFunctionGeneral(name string, f ExternalFunction, lookaheadSafe bool) error {
	if _, ok := s.externalFunctions[name]; ok {
		return fmt.Errorf("function '%s' is already bound", name)
	}
	s.externalFunctions[name] = externalFunctionDef{function: f, lookaheadSafe: lookaheadSafe}
	return nil
}

// UnbindExternalFunction unbinds an external function.
func (s *Story) UnbindExternalFunction(name string) {
	delete(s.externalFunctions, name)
}

// SetAllowExternalFunctionFallbacks says what to do when the story calls an
// EXTERNAL function that hasn't been bound. If allowed, the ink function of
// the same name is called instead, which is how a story can be tested without
// the game. Otherwise the call is an error, which is the default.
func (s *Story) SetAllowExternalFunctionFallbacks(allow bool) {
	s.allowExternalFunctionFallbacks = allow
}

// AllowExternalFunctionFallbacks reports whether an unbound EXTERNAL function
// falls back to the ink function of the same name.
func (s *Story) AllowExternalFunctionFallbacks() bool {
	return s.allowExternalFunctionFallbacks
}

// callExternalFunction calls a bound external function, or the ink function
// that stands in for it.
func (s *Story) callExternalFunction(name string, numberOfArgs int) error {
	def, bound := s.externalFunctions[name]

	// Should this function break glue? Abort run if we've already seen a
	// newline. Set a flag to tell it to restore the snapshot at the end of
	// this instruction.
	if bound && !def.lookaheadSafe && s.stateSnapshotAtLastNewline != nil {
		s.sawLookaheadUnsafeFunctionAfterNewline = true
		return nil
	}

	// Try to use fallback function?
	if !bound {
		if !s.allowExternalFunctionFallbacks {
			return fmt.Errorf("trying to call EXTERNAL function '%s' which has not been bound (and ink fallbacks disabled)", name)
		}
		fallbackFunctionContainer := s.knotContainerWithName(name)
		if fallbackFunctionContainer == nil {
			return fmt.Errorf("trying to call EXTERNAL function '%s' which has not been bound, and fallback ink function could not be found", name)
		}

		// Divert direct into fallback function and we're done
		s.state.GetCallStack().Push(PushPopTypeFunction, 0, len(s.state.GetOutputStream()))
		s.state.SetDivertedPointer(StartOf(fallbackFunctionContainer))
		return nil
	}

	// Pop arguments. They come off in reverse order.
	args := make([]any, numberOfArgs)
	for i := numberOfArgs - 1; i >= 0; i-- {
		val, err := RuntimeObjectToNative(s.state.PopEvaluationStack())
		if err != nil {
			return fmt.Errorf("failed to convert argument %d for function '%s': %v", i, name, err)
		}
		args[i] = val
	}

	// Run the function!
	result, err := def.function(args)
	if err != nil {
		return fmt.Errorf("error executing external function '%s': %v", name, err)
	}

	// Convert return value (if any) to a type that the ink engine can use.
	// The story always expects something back, so nothing becomes a void.
	returnObj, err := NativeToRuntimeObject(result)
	if err != nil {
		return fmt.Errorf("failed to convert return value from function '%s': %v", name, err)
	}
	if returnObj == nil {
		returnObj = NewVoid()
	}
	s.state.PushEvaluationStack(returnObj)

	return nil
}

// knotContainerWithName returns the knot or function with the given name, or
// nil if the story has none.
func (s *Story) knotContainerWithName(name string) *Container {
	container, _ := s.MainContent.NamedContent[name].(*Container)
	return container
}

// RuntimeObjectToNative converts a value of the story to a plain Go value: an
// int, float64, string or bool, a *List for a list or a *Path for a divert
// target. A void becomes nil.
func RuntimeObjectToNative(obj RuntimeObject) (any, error) {
	switch v := obj.(type) {
	case *Void:
		return nil, nil
	case Value:
		return v.GetValueObject(), nil
	default:
		return nil, fmt.Errorf("cannot convert runtime object of type %T to native", obj)
	}
}

// NativeToRuntimeObject converts a plain Go value to a value of the story.
// It takes what RuntimeObjectToNative returns, and any size of int or float.
// Nil stays nil.
func NativeToRuntimeObject(val any) (RuntimeObject, error) {
	if val == nil {
		return nil, nil
	}
	if value := CreateValue(val); value != nil {
		return value, nil
	}
	return nil, fmt.Errorf("cannot convert native value of type %T to runtime object", val)
}
