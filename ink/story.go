package ink

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Story is the main entry point for the ink runtime.
type Story struct {
	// stateSnapshotAtLastNewline is the state as it was when the output last
	// ended in a line break, kept while Continue looks ahead. See
	// continueSingleStep.
	stateSnapshotAtLastNewline *StoryState

	MainContent       *Container
	state             *StoryState
	ListDefinitions   *ListDefinitionsOrigin
	externalFunctions map[string]ExternalFunction
}

// ExternalFunction represents a bound external function.
type ExternalFunction func(args []any) (any, error)

// NewStory creates a new Story object from a JSON string.
//
//nolint:gocognit
func NewStory(jsonString string) (*Story, error) {
	// UseNumber keeps the difference between "4" and "4.0", which ink needs:
	// one is an int and the other a float.
	var root map[string]any
	decoder := json.NewDecoder(strings.NewReader(strings.TrimPrefix(jsonString, "\ufeff")))
	decoder.UseNumber()
	if err := decoder.Decode(&root); err != nil {
		return nil, fmt.Errorf("failed to unmarshal json: %w", err)
	}

	if err := checkInkVersion(root); err != nil {
		return nil, err
	}

	listDefsOrigin := NewListDefinitionsOrigin(nil)
	if listDefsToken, ok := root["listDefs"]; ok {
		if listDefsMap, ok := listDefsToken.(map[string]any); ok {
			defs := make([]*ListDefinition, 0)
			for name, itemsToken := range listDefsMap {
				itemsMap, ok := itemsToken.(map[string]any)
				if !ok {
					continue
				}
				items := make(map[string]int)
				for itemName, itemVal := range itemsMap {
					if val, ok := jsonInt(itemVal); ok {
						items[itemName] = val
					}
				}
				defs = append(defs, NewListDefinition(name, items))
			}
			listDefsOrigin = NewListDefinitionsOrigin(defs)
		}
	}

	rootContainer, err := JObjectToRuntime(root)
	if err != nil {
		return nil, fmt.Errorf("failed to parse root container: %w", err)
	}

	story := &Story{
		MainContent:       rootContainer,
		ListDefinitions:   listDefsOrigin,
		externalFunctions: make(map[string]ExternalFunction),
	}

	story.state = NewStoryState(story)

	err = story.ResetGlobals()
	if err != nil {
		return nil, err
	}

	return story, nil
}

// ResetGlobals runs the global declaration section to initialize variables.
func (s *Story) ResetGlobals() error {
	if _, ok := s.MainContent.NamedContent["global decl"]; ok {
		err := s.ChoosePathString("global decl")
		if err != nil {
			return err
		}
		_, err = s.ContinueMaximally()
		if err != nil {
			return err
		}
	}
	s.state.GoToStart()
	return nil
}

// State returns the current StoryState.
func (s *Story) State() *StoryState {
	return s.state
}

// GetListDefinitions returns the list definitions for the story.
func (s *Story) GetListDefinitions() *ListDefinitionsOrigin {
	return s.ListDefinitions
}

// Continue continues the story evaluation and returns the next line of text.
//
// If the story content causes an error, e.g. an operator used on a type that
// doesn't support it, the story ends, the error is recorded (see HasError and
// GetCurrentErrors) and Continue returns the text produced so far along with
// a non-nil error. Recorded errors stay until ResetErrors is called.
func (s *Story) Continue() (string, error) {
	err := s.continueInternal(0)
	if err != nil {
		return "", err
	}
	return s.CurrentText(), s.errorSummary()
}

// errorSummary describes the errors recorded on the state as a single error,
// or returns nil if there are none.
func (s *Story) errorSummary() error {
	storyErrors := s.state.GetCurrentErrors()
	if len(storyErrors) == 0 {
		return nil
	}
	plural := "s"
	if len(storyErrors) == 1 {
		plural = ""
	}
	return &StoryException{
		Message: fmt.Sprintf("Ink had %d error%s. The first issue was: %s", len(storyErrors), plural, storyErrors[0]),
	}
}

// HasError reports whether the story has recorded any errors.
func (s *Story) HasError() bool {
	return s.state.HasError()
}

// GetCurrentErrors returns the errors recorded while the story ran.
func (s *Story) GetCurrentErrors() []string {
	return s.state.GetCurrentErrors()
}

// HasWarning reports whether the story has recorded any warnings.
func (s *Story) HasWarning() bool {
	return s.state.HasWarning()
}

// GetCurrentWarnings returns the warnings recorded while the story ran.
func (s *Story) GetCurrentWarnings() []string {
	return s.state.GetCurrentWarnings()
}

// ResetErrors clears the recorded errors and warnings.
func (s *Story) ResetErrors() {
	s.state.CurrentErrors = nil
	s.state.CurrentWarnings = nil
}

// addError records an error in the story content and ends the story, as the
// reference runtimes do: carrying on after a failed operation would only
// produce nonsense.
func (s *Story) addError(message string) {
	if pointer := s.state.GetCurrentPointer(); !pointer.IsNull() {
		message = fmt.Sprintf("RUNTIME ERROR: (%s): %s", pointer.Path().String(), message)
	} else {
		message = "RUNTIME ERROR: " + message
	}
	s.state.AddError(message)
	s.state.ForceEnd()
}

// BuildStringOfHierarchy returns a readable dump of the story's content
// tree, for debugging.
func (s *Story) BuildStringOfHierarchy() string {
	return s.MainContent.BuildStringOfHierarchy()
}

// GetVariablesState returns the story's global variables.
func (s *Story) GetVariablesState() *VariablesState {
	return s.state.GetVariablesState()
}

const (
	// inkVersionCurrent is the version of the compiled ink format that this
	// runtime is written against.
	inkVersionCurrent = 21
	// inkVersionMinimumCompatible is the oldest format that can be loaded.
	inkVersionMinimumCompatible = 18
)

func checkInkVersion(root map[string]any) error {
	versionToken, ok := root["inkVersion"]
	if !ok {
		return errors.New("ink version number not found. Are you sure it's a valid .ink.json file?")
	}
	version, ok := jsonInt(versionToken)
	if !ok {
		return fmt.Errorf("ink version number is not a number: %v", versionToken)
	}
	if version > inkVersionCurrent {
		return errors.New("version of ink used to build story was newer than the current version of the engine")
	}
	if version < inkVersionMinimumCompatible {
		return errors.New("version of ink used to build story is too old to be loaded by this version of the engine")
	}
	return nil
}

// ContinueMaximally continues the story until it stops (e.g. at a choice or end).
func (s *Story) ContinueMaximally() (string, error) {
	var sb strings.Builder
	for s.canContinueInternal() {
		text, err := s.Continue()
		if err != nil {
			return sb.String(), err
		}
		sb.WriteString(text)
	}
	return sb.String(), nil
}

// CurrentText returns the text of the line that Continue produced.
func (s *Story) CurrentText() string {
	return s.state.CurrentText()
}

// outputStateChange describes what has happened to the output since the
// story last reached the end of a line.
type outputStateChange int

const (
	outputNoChange outputStateChange = iota
	outputExtendedBeyondNewline
	outputNewlineRemoved
)

func (s *Story) continueInternal(millisecsLimitAsync float64) error {
	_ = millisecsLimitAsync // Unused currently, but part of standard structure

	// Ensure root has path? GetPath initializes it if nil.
	s.MainContent.GetPath()

	s.state.ResetOutput()
	s.stateSnapshotAtLastNewline = nil

	// Step loop
	outputStreamEndsInNewline := false
	for s.canContinueInternal() {
		var err error
		outputStreamEndsInNewline, err = s.continueSingleStep()
		if err != nil {
			return err
		}
		if outputStreamEndsInNewline {
			break
		}
	}

	// A line break at the very end of the content was held back in case
	// something glued onto it. Nothing did, so nothing needs undoing.
	s.stateSnapshotAtLastNewline = nil

	// Move generated choices to current choices
	if len(s.state.GeneratedChoices) > 0 {
		s.state.CurrentChoices = append(s.state.CurrentChoices, s.state.GeneratedChoices...)
		if s.state.CurrentFlow != nil {
			s.state.CurrentFlow.CurrentChoices = append(s.state.CurrentFlow.CurrentChoices, s.state.GeneratedChoices...)
		}
		s.state.GeneratedChoices = make([]*Choice, 0)
	}

	return nil
}

// continueSingleStep runs one step of the story and reports whether the
// current line is complete.
//
// Reaching a line break doesn't mean that the line is finished: the content
// that follows may start with glue, which removes the break, or be a function
// call that prints nothing. So when the output ends in a line break, the
// state is saved and the story carries on, looking ahead. As soon as more
// text appears the line was finished after all, and the saved state is
// restored so that the text is produced again by the next Continue. If the
// line break disappears instead, the saved state is dropped.
func (s *Story) continueSingleStep() (bool, error) {
	if err := s.step(); err != nil {
		return false, err
	}

	// Don't save/rewind during string evaluation, which is e.g. used for choices
	if s.state.InStringEvaluation() {
		return false, nil
	}

	// We previously found a newline, but were we just double checking that
	// it wouldn't immediately be removed by glue?
	if s.stateSnapshotAtLastNewline != nil {
		change := calculateNewlineOutputStateChange(
			s.stateSnapshotAtLastNewline.CurrentText(), s.state.CurrentText())

		switch change {
		case outputExtendedBeyondNewline:
			// The last time we saw a newline, it was definitely the end of
			// the line, so we want to rewind to that point.
			s.state = s.stateSnapshotAtLastNewline
			s.stateSnapshotAtLastNewline = nil
			return true, nil
		case outputNewlineRemoved:
			// Newline that previously existed is no longer valid - e.g.
			// glue was encountered that caused it to be removed.
			s.stateSnapshotAtLastNewline = nil
		case outputNoChange:
		}
	}

	// Current content ends in a newline - approaching end of our evaluation
	if s.state.OutputStreamEndsInNewline() {
		if s.canContinueInternal() {
			// If we can continue evaluation for a bit: create a snapshot in
			// case we need to rewind. We're going to continue stepping in
			// case we see glue or some non-text content such as choices.
			if s.stateSnapshotAtLastNewline == nil {
				s.stateSnapshotAtLastNewline = s.state
				s.state = s.state.Copy()
			}
		} else {
			// Can't continue, so we're about to exit - make sure we don't
			// have an old state hanging around.
			s.stateSnapshotAtLastNewline = nil
		}
	}

	return false, nil
}

// calculateNewlineOutputStateChange compares the text at the last line break
// with the text now.
func calculateNewlineOutputStateChange(prevText, currText string) outputStateChange {
	// Simple case: nothing's changed, and we still have a newline at the end
	// of the current content
	newlineStillExists := len(currText) >= len(prevText) && prevText != "" && currText[len(prevText)-1] == '\n'
	if len(prevText) == len(currText) && newlineStillExists {
		return outputNoChange
	}

	// Old newline has been removed, it wasn't the end of the line after all
	if !newlineStillExists {
		return outputNewlineRemoved
	}

	// There must be new content - check whether it's just whitespace
	for i := len(prevText); i < len(currText); i++ {
		if c := currText[i]; c != ' ' && c != '\t' {
			return outputExtendedBeyondNewline
		}
	}

	// There's new text but it's just spaces and tabs, so there's still the
	// potential for glue to kill the newline.
	return outputNoChange
}

// CanContinueInternal checks if the story logic can continue stepping.
func (s *Story) canContinueInternal() bool {
	return !s.state.GetCurrentPointer().IsNull()
}

// CanContinue checks if the story has more content to yield immediately.
// If true, the user can call Continue().
func (s *Story) CanContinue() bool {
	return s.canContinueInternal() && len(s.state.CurrentChoices) == 0
}

func (s *Story) processChoice(choicePoint *ChoicePoint) *Choice {
	showChoice := true

	// 1. Condition
	if choicePoint.HasCondition {
		conditionValue := s.state.PopEvaluationStack()
		if !s.IsTruthy(conditionValue) {
			showChoice = false
		}
	}

	startText := ""
	choiceOnlyText := ""
	// TODO: Implement support for choice tags.

	// 2. Choice Only Content (Pop from stack)
	if choicePoint.HasChoiceOnlyContent {
		obj := s.state.PopEvaluationStack()
		if strVal, ok := obj.(*StringValue); ok {
			choiceOnlyText = strVal.Value
		}
		// TODO: Handle tags which might be popped too?
	}

	// 3. Start Content
	if choicePoint.HasStartContent {
		obj := s.state.PopEvaluationStack()
		if strVal, ok := obj.(*StringValue); ok {
			startText = strVal.Value
		}
	}

	if !showChoice {
		return nil
	}

	text := startText + choiceOnlyText

	choice := NewChoice()
	choice.Text = text
	choice.SetPathStringOnChoice(choicePoint.PathStringOnChoice)

	// Resolve Absolute Path for Target
	// ChoicePoint path is the base.
	// TargetPath string is relative to it (usually).
	cpPath := choicePoint.GetPath()
	relPath := NewPathFromString(choicePoint.PathStringOnChoice)
	choice.TargetPath = cpPath.PathByAppendingPath(relPath)

	choice.Index = len(s.state.GeneratedChoices)
	choice.SourcePath = cpPath.String()

	// Flags
	choice.OriginalThreadIndex = len(s.state.GetCallStack().Threads) - 1
	choice.IsInvisibleDefault = choicePoint.IsInvisibleDefault

	s.state.GeneratedChoices = append(s.state.GeneratedChoices, choice)

	return choice
}

// GetCurrentChoices returns the list of current choices.
func (s *Story) GetCurrentChoices() []*Choice {
	return s.state.CurrentChoices
}

// ChoosePathString moves the instruction pointer to the path given by the string.
func (s *Story) ChoosePathString(path string) error {
	p := NewPathFromString(path)
	pointer := s.PointerAtPath(p)
	if pointer.IsNull() {
		return fmt.Errorf("path not found: %s", path)
	}
	s.state.SetCurrentPointer(pointer)
	s.state.CurrentChoices = make([]*Choice, 0)
	if s.state.CurrentFlow != nil {
		s.state.CurrentFlow.CurrentChoices = make([]*Choice, 0)
	}
	return nil
}

// ChooseChoiceIndex chooses a choice by its index.
func (s *Story) ChooseChoiceIndex(index int) error {
	if index < 0 || index >= len(s.state.CurrentChoices) {
		return fmt.Errorf("choice out of range")
	}

	choice := s.state.CurrentChoices[index]

	// Allow thread jumping etc (Simplified for now)

	// Divert
	s.state.SetCurrentPointer(s.PointerAtPath(choice.TargetPath))
	s.state.CurrentChoices = make([]*Choice, 0)
	if s.state.CurrentFlow != nil {
		s.state.CurrentFlow.CurrentChoices = make([]*Choice, 0)
	}

	return nil
}

func (s *Story) step() error {
	shouldAddToStream := true

	// Get current pointer
	pointer := s.state.GetCurrentPointer()
	if pointer.IsNull() {
		// End of content
		return nil
	}

	// Step directly to the first element of content in a container (if necessary)
	obj := pointer.Resolve()

	// Handle container entry (drilling down)
	// Iterate while we are pointing at a container
	// In Java: while(containerToEnter != nil) ...
	for obj != nil {
		container, isContainer := obj.(*Container)
		if !isContainer {
			break
		}

		// Mark container as being entered
		s.state.IncrementVisitCountForContainer(container)

		// No content? the most we can do is step past it
		if len(container.Content) == 0 {
			break
		}

		// Enter container
		pointer = StartOf(container)

		obj = pointer.Resolve()
	}

	s.state.SetCurrentPointer(pointer)

	// Verification after entry
	// If the container was empty, we stopped at the container itself.
	// But the pointer is still pointing at the container in the parent.
	// The nextContent() call effectively steps over it.

	// TODO: Profiler step

	// Is the current content Object:
	// - Normal content
	// - Or a logic/flow statement - if so, do it
	// - Stop flow if we hit a stack pop when we're unable to pop

	currentContentObj := pointer.Resolve()
	isLogicOrFlowControl := s.PerformLogicAndFlowControl(currentContentObj)

	// Has flow been forced to end by flow control above?
	if s.state.GetCurrentPointer().IsNull() {
		return nil
	}

	if isLogicOrFlowControl {
		shouldAddToStream = false
	}

	// TODO: Choice with condition?

	// If the container has no content, then it will be the "content" itself,
	// but we skip over it.
	if _, ok := currentContentObj.(*Container); ok {
		shouldAddToStream = false
	}

	// Content to add to evaluation stack or the output stream
	if shouldAddToStream {
		// TODO: VariablePointerValue context fix

		// Expression evaluation content
		if s.state.GetInExpressionEvaluation() {
			s.state.PushEvaluationStack(currentContentObj)
		} else {
			// Output stream content
			s.state.PushToOutputStream(currentContentObj)
		}
	}

	// Increment the content pointer, following diverts if necessary
	err := s.NextContent()
	if err != nil {
		return err
	}

	// TODO: StartThread command check

	return nil
}

// NextContent moves the instruction pointer to the next content.
func (s *Story) NextContent() error {
	// Setting previousContentObject is critical for VisitChangedContainersDueToDivert
	s.state.SetPreviousPointer(s.state.GetCurrentPointer())

	// Divert step?
	if !s.state.GetDivertedPointer().IsNull() {
		s.state.SetCurrentPointer(s.state.GetDivertedPointer())
		s.state.SetDivertedPointer(NullPointer)

		// TODO: visitChangedContainersDueToDivert()

		// Diverted location has valid content?
		if !s.state.GetCurrentPointer().IsNull() {
			return nil
		}

		// Otherwise drop down and attempt to increment
	}

	successfulPointerIncrement := s.IncrementContentPointer()

	// Ran out of content? Try to auto-exit from a function,
	// or finish evaluating the content of a thread
	if !successfulPointerIncrement {
		didPop := false

		switch {
		case s.state.GetCallStack().CanPopType(PushPopTypeFunction):
			err := s.state.PopCallStack(PushPopTypeFunction)
			if err != nil {
				s.state.AddError(fmt.Sprintf("Failed to pop callstack: %v", err))
			}

			if s.state.GetInExpressionEvaluation() {
				s.state.PushEvaluationStack(NewVoid())
			}
			didPop = true
		case s.state.GetCallStack().CanPop():
			// Auto-pop ANY other type (Tunnel, etc)
			// We effectively finished the content of a container that was pushed to the stack
			err := s.state.PopCallStack(s.state.GetCallStack().CurrentElement().Type)
			if err != nil {
				s.state.AddError(fmt.Sprintf("Failed to pop callstack: %v", err))
			}
			didPop = true
		default:
			s.state.TryExitFunctionEvaluationFromGame()
		}

		// Step past the point where we last called out

		if didPop && !s.state.GetCurrentPointer().IsNull() {
			return s.NextContent()
		}
	}
	return nil
}

// IncrementContentPointer increments the execution pointer.
func (s *Story) IncrementContentPointer() bool {
	successfulIncrement := true

	pointer := s.state.GetCurrentPointer() // Copy
	pointer.Index++

	// Each time we step off the end, we fall out to the next container
	for pointer.Container != nil && pointer.Index >= len(pointer.Container.Content) {
		successfulIncrement = false

		parent := pointer.Container.GetParent()
		nextAncestor, ok := parent.(*Container)
		if !ok || nextAncestor == nil {
			break
		}

		// Find index of current container in ancestor
		// We don't have indexOf easily unless we scan.
		// Optimized: Container usually knows its index? No.
		// Scan for now.
		indexInAncestor := -1
		for i, c := range nextAncestor.Content {
			if c == pointer.Container {
				indexInAncestor = i
				break
			}
		}

		if indexInAncestor == -1 {
			break
		}

		pointer = NewPointer(nextAncestor, indexInAncestor)

		// Increment to next content in outer container
		pointer.Index++

		successfulIncrement = true
	}

	if !successfulIncrement {
		pointer = NullPointer
	}

	s.state.SetCurrentPointer(pointer)

	return successfulIncrement
}

// PerformLogicAndFlowControl executes the logic and flow control for the given content.
func (s *Story) PerformLogicAndFlowControl(content RuntimeObject) bool {
	if content == nil {
		return false
	}

	if c, ok := content.(*ControlCommand); ok {
		return s.performControlCommand(c)
	}
	if d, ok := content.(*Divert); ok {
		return s.performDivert(d)
	}
	if v, ok := content.(*VariableReference); ok {
		return s.performVariableReference(v)
	}
	if v, ok := content.(*VariableAssignment); ok {
		return s.performVariableAssignment(v)
	}
	if n, ok := content.(*NativeFunctionCall); ok {
		return s.performNativeFunction(n)
	}

	if c, ok := content.(*ChoicePoint); ok {
		s.processChoice(c)
		return true
	}

	return false
}

// IsTruthy treats a runtime object as a boolean.
func (s *Story) IsTruthy(obj RuntimeObject) bool {
	if obj == nil {
		return false
	}
	if val, ok := obj.(Value); ok {
		return val.IsTruthy()
	}
	return true // Objects are truthy?
}

// PointerAtPath returns the pointer at a path.
func (s *Story) PointerAtPath(path *Path) Pointer {
	if path == nil || len(path.Components) == 0 {
		return NullPointer
	}

	var currentObj RuntimeObject = s.MainContent

	for _, component := range path.Components {
		// If current object is a container, try to find child
		container, isContainer := currentObj.(*Container)

		if !isContainer {
			// PATCH: Approximate Path Resolution
			// The Ink compiler sometimes generates paths that imply a hierarchical structure
			// (e.g., "0.0.c-0") where the runtime object structure is actually flattened
			// (e.g., the object at "0.0" is a leaf StringValue, and "c-0" is its sibling).
			//
			// In the reference C# and Java implementations, this overlap is handled by a "fuzzy"
			// or "approximate" resolution where it stops at the leaf node and returns it,
			// or (in this specific fix) we attempt to find the target component in the *parent* container,
			// effectively treating the leaf node as transparent context.
			//
			// This is critical for resolving choices nested in simple flow gathering points.
			parent := currentObj.GetParent()
			if parentContainer, ok := parent.(*Container); ok {
				child, err := parentContainer.ContentAtPathComponent(component)
				if err == nil {
					currentObj = child
					continue
				}
			}

			return NullPointer
		}

		child, err := container.ContentAtPathComponent(component)
		if err != nil {
			return NullPointer
		}
		currentObj = child
	}

	// If the target is a container, we want to point to the start of its content
	if container, ok := currentObj.(*Container); ok {
		return StartOf(container)
	}

	return s.PointerAtContent(currentObj)
}

// PointerAtContent returns the pointer for a content object.
func (s *Story) PointerAtContent(obj RuntimeObject) Pointer {
	if obj == nil {
		return NullPointer
	}
	parent := obj.GetParent()
	if parent == nil {
		if c, ok := obj.(*Container); ok {
			return StartOf(c)
		}
		return NullPointer
	}

	container, ok := parent.(*Container)
	if !ok {
		return NullPointer
	}

	for i, c := range container.Content {
		if c == obj {
			return NewPointer(container, i)
		}
	}

	return NullPointer
}

func (s *Story) performControlCommand(evalCommand *ControlCommand) bool {
	switch evalCommand.CommandType {
	case CommandTypeEvalStart:
		s.state.SetInExpressionEvaluation(true)
		return true
	case CommandTypeEvalEnd:
		s.state.SetInExpressionEvaluation(false)
		return true
	case CommandTypeEvalOutput:
		s.evalOutput()
		return true
	case CommandTypeBeginString:
		s.state.PushToOutputStream(evalCommand)
		s.state.SetInExpressionEvaluation(false)
		return true
	case CommandTypeEndString:
		s.endString()
		return true
	case CommandTypeNoOp:
		return true
	case CommandTypeDuplicate:
		s.state.PushEvaluationStack(s.state.PeekEvaluationStack())
		return true
	case CommandTypePopEvaluatedValue:
		s.state.PopEvaluationStack()
		return true
	case CommandTypePopFunction, CommandTypePopTunnel:
		s.popFunctionOrTunnel(evalCommand.CommandType)
		return true
	case CommandTypeStartThread:
		s.state.InThreadGeneration = true
		return true
	case CommandTypeDone:
		if s.state.GetCallStack().CanPopThread() {
			s.state.GetCallStack().PopThread()
			s.state.SetDivertedPointer(s.state.GetCurrentPointer())
			return true
		}
		s.state.SetCurrentPointer(NullPointer)
		return true
	case CommandTypeChoiceCount, CommandTypeTurns, CommandTypeTurnsSince, CommandTypeReadCount,
		CommandTypeRandom, CommandTypeSeedRandom, CommandTypeVisitIndex, CommandTypeSequenceShuffleIndex,
		CommandTypeListFromInt, CommandTypeListRange, CommandTypeListRandom,
		CommandTypeBeginTag, CommandTypeEndTag:
		// Stories that use these load, but can't be run correctly yet. Say so
		// rather than carry on and produce the wrong text.
		s.addError(fmt.Sprintf("the control command '%s' is not supported by this runtime yet", evalCommand.CommandType))
		return true
	}
	return true
}

// evalOutput moves the value on top of the evaluation stack to the output
// stream, as text.
func (s *Story) evalOutput() {
	// If the expression turned out to be empty, there may not be anything on the stack
	if len(s.state.EvaluationStack) == 0 {
		return
	}
	output := s.state.PopEvaluationStack()

	// Functions may evaluate to Void, in which case we skip output
	if _, isVoid := output.(*Void); isVoid {
		return
	}

	// The output rules (glue, whitespace) work on text, so numbers and lists
	// go into the output stream as text too.
	s.state.PushToOutputStream(NewStringValue(fmt.Sprint(output)))
}

// popFunctionOrTunnel returns from a function or a tunnel. A tunnel can
// return to a divert target left on the evaluation stack ("->-> target").
func (s *Story) popFunctionOrTunnel(commandType CommandType) {
	if commandType == CommandTypePopFunction {
		_ = s.state.PopCallStack(PushPopTypeFunction)
		return
	}

	if len(s.state.EvaluationStack) > 0 {
		if divertVal, ok := s.state.PeekEvaluationStack().(*DivertTargetValue); ok {
			s.state.PopEvaluationStack()
			if err := s.state.PopCallStack(PushPopTypeTunnel); err != nil {
				s.state.AddError(fmt.Sprintf("formatting error: %v", err))
			}
			s.state.SetDivertedPointer(s.PointerAtPath(divertVal.GetTargetPath()))
			return
		}
	}

	_ = s.state.PopCallStack(PushPopTypeTunnel)
}

//nolint:gocognit
func (s *Story) performDivert(divert *Divert) bool {
	if s.state.InThreadGeneration {
		if divert.PushesToStack {
			s.state.CallStack.Push(divert.StackPushType, 0, len(s.state.GetOutputStream()))
		}

		s.state.InThreadGeneration = false
		s.state.CallStack.PushThread()

		prevThread := s.state.CallStack.Threads[len(s.state.CallStack.Threads)-2]
		elem := prevThread.CallStack[len(prevThread.CallStack)-1]
		elem.CurrentPointer.Index++
	}

	if divert.IsConditional {
		if len(s.state.EvaluationStack) > 0 {
			cond := s.state.PopEvaluationStack()
			if !s.IsTruthy(cond) {
				return true
			}
		}
	}

	if divert.IsExternal {
		err := s.callExternalFunction(divert.TargetPath.String(), divert.ExternalArgs)
		if err != nil {
			s.addError(err.Error())
		}
		return true
	}

	targetPath := divert.TargetPath

	if divert.VariableDivertName != "" {
		val := s.state.GetVariablesState().GetVariableWithName(divert.VariableDivertName)
		if val != nil {
			if dv, ok := val.(*DivertTargetValue); ok {
				targetPath = dv.GetTargetPath()
			}
		}
	}

	if divert.PushesToStack {
		s.state.CallStack.Push(divert.StackPushType, 0, len(s.state.GetOutputStream()))
	}

	if targetPath == nil && divert.VariableDivertName == "" {
		return true
	}

	if targetPath != nil && targetPath.IsRelative {
		ptr := s.state.GetCurrentPointer()
		if !ptr.IsNull() {
			targetPath = ptr.Path().PathByAppendingPath(targetPath)
		}
	}

	s.state.SetDivertedPointer(s.PointerAtPath(targetPath))
	return true
}

func (s *Story) performVariableReference(varRef *VariableReference) bool {
	// Explicit read count value
	if varRef.PathForCount != nil {
		container := s.PointerAtPath(s.absolutePath(varRef, varRef.PathForCount)).Container
		if container == nil {
			s.addError("read count target not found: " + varRef.PathForCount.String())
			return true
		}
		s.state.PushEvaluationStack(NewIntValue(s.state.VisitCountForContainer(container)))
		return true
	}

	val := s.state.GetVariablesState().GetVariableWithName(varRef.Name)
	if val == nil {
		s.state.AddWarning("Variable not found: " + varRef.Name)
		val = NewIntValue(0)
	}
	s.state.PushEvaluationStack(val)
	return true
}

func (s *Story) performVariableAssignment(varAss *VariableAssignment) bool {
	val := s.state.PopEvaluationStack()
	if val == nil {
		return true
	}
	err := s.state.GetVariablesState().Assign(varAss, val)
	if err != nil {
		s.state.AddError(err.Error())
		return true
	}
	return true
}

func (s *Story) performNativeFunction(nativeFunc *NativeFunctionCall) bool {
	params := make([]RuntimeObject, nativeFunc.NumberOfParameters)
	for i := nativeFunc.NumberOfParameters - 1; i >= 0; i-- {
		params[i] = s.state.PopEvaluationStack()
	}
	result, err := nativeFunc.Call(params)
	if err != nil {
		s.addError(err.Error())
		return true
	}
	s.state.PushEvaluationStack(result)
	return true
}

// absolutePath resolves a path that may be relative to a piece of content.
func (s *Story) absolutePath(obj RuntimeObject, path *Path) *Path {
	if !path.IsRelative {
		return path
	}
	return obj.GetPath().PathByAppendingPath(path)
}

// endString finishes a string that was started with BeginString: the text
// that was output since then is taken back out of the output stream, joined,
// and pushed onto the evaluation stack as a single string value.
func (s *Story) endString() {
	stream := s.state.GetOutputStream()

	var tags []RuntimeObject
	var parts []string

	outputCountConsumed := 0
	for i := len(stream) - 1; i >= 0; i-- {
		obj := stream[i]
		outputCountConsumed++

		if cmd, ok := obj.(*ControlCommand); ok && cmd.CommandType == CommandTypeBeginString {
			break
		}
		switch content := obj.(type) {
		case *Tag:
			tags = append(tags, content)
		case *StringValue:
			parts = append(parts, content.Value)
		}
	}

	// Consume the content that was produced for this string
	s.state.PopFromOutputStream(outputCountConsumed)

	// Rescue the tags that we want actually to keep on the output stack
	// rather than consume as part of the string we're building.
	for i := len(tags) - 1; i >= 0; i-- {
		s.state.PushToOutputStream(tags[i])
	}

	// The parts were collected back to front
	var sb strings.Builder
	for i := len(parts) - 1; i >= 0; i-- {
		sb.WriteString(parts[i])
	}

	// Return to expression evaluation (from content mode)
	s.state.SetInExpressionEvaluation(true)
	s.state.PushEvaluationStack(NewStringValue(sb.String()))
}
