package ink

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf16"
)

// Story is the main entry point for the ink runtime.
type Story struct {
	// stateSnapshotAtLastNewline is the state as it was when the output last
	// ended in a line break, kept while Continue looks ahead. See
	// continueSingleStep.
	stateSnapshotAtLastNewline *StoryState

	// sawLookaheadUnsafeFunctionAfterNewline is set when the story, looking
	// ahead, reaches an external function that must not be called early.
	sawLookaheadUnsafeFunctionAfterNewline bool

	// recursiveContinueCount counts the calls to Continue that are running.
	// There is more than one when game code that the story called runs the
	// story again, e.g. with EvaluateFunction.
	recursiveContinueCount int

	MainContent     *Container
	state           *StoryState
	ListDefinitions *ListDefinitionsOrigin

	externalFunctions              map[string]externalFunctionDef
	allowExternalFunctionFallbacks bool
	variableObservers              map[string][]VariableObserver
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
		externalFunctions: make(map[string]externalFunctionDef),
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

// ResetState starts the story again from the beginning, with every variable
// back at its initial value and no flows other than the default one.
func (s *Story) ResetState() error {
	s.stateSnapshotAtLastNewline = nil
	s.state = NewStoryState(s)
	return s.ResetGlobals()
}

// SwitchFlow makes the flow with the given name the current one, creating it
// if it doesn't exist yet.
//
// A flow is a separate thread of the story with its own position, output and
// choices, so that several parts of one story can be played side by side, e.g.
// conversations with different characters. Variables and visit counts are
// shared between flows. A new flow starts at the top of the story; use
// ChoosePathString to send it somewhere.
func (s *Story) SwitchFlow(flowName string) error {
	return s.state.SwitchFlow(flowName)
}

// RemoveFlow discards a flow that was created with SwitchFlow. If it is the
// current flow, the story returns to the default flow.
func (s *Story) RemoveFlow(flowName string) error {
	return s.state.RemoveFlow(flowName)
}

// SwitchToDefaultFlow returns to the flow that the story started in.
func (s *Story) SwitchToDefaultFlow() {
	s.state.SwitchToDefaultFlow()
}

// CurrentFlowName returns the name of the flow that the story is running in.
func (s *Story) CurrentFlowName() string {
	return s.state.CurrentFlowName()
}

// AliveFlowNames returns the names of the flows that have been created with
// SwitchFlow and not removed. The default flow is not included.
func (s *Story) AliveFlowNames() []string {
	return s.state.AliveFlowNames()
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
	for s.CanContinue() {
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

// GetCurrentTags returns the tags of the line that Continue produced, e.g.
// "red" for the line "A red sequence. # red".
func (s *Story) GetCurrentTags() []string {
	return s.state.GetCurrentTags()
}

// GetGlobalTags returns the tags at the very top of the story, which
// usually describe it as a whole (e.g. "author: Joe").
func (s *Story) GetGlobalTags() ([]string, error) {
	return s.TagsForContentAtPath("")
}

// TagsForContentAtPath returns the tags at the start of a knot or stitch,
// e.g. "knot" or "knot.stitch", without running the story. Only tags that
// are plain text can be read this way.
func (s *Story) TagsForContentAtPath(path string) ([]string, error) {
	// Expected to be global story, knot or stitch
	flowContainer := s.containerAtPath(NewPathFromString(path))
	if flowContainer == nil {
		return nil, fmt.Errorf("content not found at path: %s", path)
	}
	for len(flowContainer.Content) > 0 {
		firstContent, ok := flowContainer.Content[0].(*Container)
		if !ok {
			break
		}
		flowContainer = firstContent
	}

	// Any initial tag objects count as the "main tags" associated with that
	// story/knot/stitch
	var tags []string
	inTag := false
	for _, content := range flowContainer.Content {
		command, isCommand := content.(*ControlCommand)
		switch {
		case isCommand && command.CommandType == CommandTypeBeginTag:
			inTag = true
		case isCommand && command.CommandType == CommandTypeEndTag:
			inTag = false
		case inTag:
			text, isText := content.(*StringValue)
			if !isText {
				return nil, errors.New("tag contained non-text content. Only plain text is allowed when using " +
					"GetGlobalTags or TagsForContentAtPath. If you want to evaluate dynamic content, you need " +
					"to use Continue")
			}
			tags = append(tags, text.Value)
		default:
			// Any other content - we're done. We only recognize initial
			// text-only tags
			return tags, nil
		}
	}
	return tags, nil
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

	s.recursiveContinueCount++
	defer func() { s.recursiveContinueCount-- }()

	s.state.DidSafeExit = false
	s.state.ResetOutput()

	// A Continue that runs inside another one, because the story called game
	// code that runs the story, has a line of its own to look ahead on.
	outerSnapshot := s.stateSnapshotAtLastNewline
	s.stateSnapshotAtLastNewline = nil
	defer func() { s.stateSnapshotAtLastNewline = outerSnapshot }()

	// It's possible for ink to call game to call ink to call game etc. In
	// this case, we only want to batch observe variable changes for the
	// outermost call.
	if s.recursiveContinueCount == 1 {
		s.state.GetVariablesState().SetBatchObservingVariableChanges(true)
	}

	for s.state.CanContinue() {
		outputStreamEndsInNewline, err := s.continueSingleStep()
		if err != nil {
			return err
		}
		if outputStreamEndsInNewline {
			break
		}
	}

	// Need to rewind, due to evaluating further than we should?
	if s.stateSnapshotAtLastNewline != nil {
		s.state = s.stateSnapshotAtLastNewline
		s.stateSnapshotAtLastNewline = nil
	}

	// Finished a section of content / reached a choice point?
	if !s.state.CanContinue() {
		s.checkEndOfContent()
	}
	s.state.DidSafeExit = false
	s.sawLookaheadUnsafeFunctionAfterNewline = false

	// Tell the observers about the variables that changed, all in one go
	if s.recursiveContinueCount == 1 {
		s.state.GetVariablesState().SetBatchObservingVariableChanges(false)
	}

	return nil
}

// checkEndOfContent reports the story stopping somewhere that it shouldn't:
// content has to finish with a choice, a "-> DONE" or an "-> END".
func (s *Story) checkEndOfContent() {
	callStack := s.state.GetCallStack()

	if callStack.CanPopThread() {
		s.addError("Thread available to pop, threads should always be flat by the end of evaluation?")
	}

	if len(s.state.GetGeneratedChoices()) > 0 || s.state.DidSafeExit {
		return
	}

	switch {
	case callStack.CanPopType(PushPopTypeTunnel):
		s.addError("unexpectedly reached end of content. Do you need a '->->' to return from a tunnel?")
	case callStack.CanPopType(PushPopTypeFunction):
		s.addError("unexpectedly reached end of content. Do you need a '~ return'?")
	case !callStack.CanPop():
		s.addError("ran out of content. Do you need a '-> DONE' or '-> END'?")
	default:
		s.addError("unexpectedly reached end of content for unknown reason. Please debug compiler!")
	}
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

	// Run out of content and we have a default invisible choice that we can follow?
	if !s.state.CanContinue() && !s.state.GetCallStack().ElementIsEvaluateFromGame() {
		s.tryFollowDefaultInvisibleChoice()
	}

	// Don't save/rewind during string evaluation, which is e.g. used for choices
	if s.state.InStringEvaluation() {
		return false, nil
	}

	// We previously found a newline, but were we just double checking that
	// it wouldn't immediately be removed by glue?
	if s.stateSnapshotAtLastNewline != nil {
		// Has proper text or a tag been added? Then we know that the newline
		// that was previously added is definitely the end of the line.
		change := calculateNewlineOutputStateChange(
			s.stateSnapshotAtLastNewline.CurrentText(), s.state.CurrentText(),
			len(s.stateSnapshotAtLastNewline.GetCurrentTags()), len(s.state.GetCurrentTags()))

		switch {
		case change == outputExtendedBeyondNewline || s.sawLookaheadUnsafeFunctionAfterNewline:
			// The last time we saw a newline, it was definitely the end of
			// the line, so we want to rewind to that point.
			s.state = s.stateSnapshotAtLastNewline
			s.stateSnapshotAtLastNewline = nil
			return true, nil
		case change == outputNewlineRemoved:
			// Newline that previously existed is no longer valid - e.g.
			// glue was encountered that caused it to be removed.
			s.stateSnapshotAtLastNewline = nil
		}
	}

	// Current content ends in a newline - approaching end of our evaluation
	if s.state.OutputStreamEndsInNewline() {
		if s.state.CanContinue() {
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

// calculateNewlineOutputStateChange compares the text and the number of tags
// at the last line break with what there is now.
func calculateNewlineOutputStateChange(prevText, currText string, prevTagCount, currTagCount int) outputStateChange {
	// Simple case: nothing's changed, and we still have a newline at the end
	// of the current content
	newlineStillExists := len(currText) >= len(prevText) && prevText != "" && currText[len(prevText)-1] == '\n'
	if prevTagCount == currTagCount && len(prevText) == len(currText) && newlineStillExists {
		return outputNoChange
	}

	// Old newline has been removed, it wasn't the end of the line after all
	if !newlineStillExists {
		return outputNewlineRemoved
	}

	// Tag added - definitely the start of a new line
	if currTagCount > prevTagCount {
		return outputExtendedBeyondNewline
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

// CanContinue checks if the story has more content to yield immediately.
// If true, the user can call Continue().
func (s *Story) CanContinue() bool {
	return s.state.CanContinue()
}

// tryFollowDefaultInvisibleChoice follows a fallback choice, if that is the
// only kind of choice left. It reports whether it did.
func (s *Story) tryFollowDefaultInvisibleChoice() bool {
	allChoices := s.state.GetCurrentChoices()

	// Is a default invisible choice the ONLY choice?
	var invisibleChoices []*Choice
	for _, c := range allChoices {
		if c.IsInvisibleDefault {
			invisibleChoices = append(invisibleChoices, c)
		}
	}
	if len(invisibleChoices) == 0 || len(allChoices) > len(invisibleChoices) {
		return false
	}

	choice := invisibleChoices[0]
	callStack := s.state.GetCallStack()

	// Invisible choice may have been generated on a different thread, in
	// which case we need to restore it before we continue
	if choice.ThreadAtGeneration != nil {
		callStack.SetCurrentThread(choice.ThreadAtGeneration)
	}

	// If there's a chance that this state will be rolled back to before the
	// invisible choice then make sure that the choice thread is left intact,
	// and it isn't re-entered in an old state.
	if s.stateSnapshotAtLastNewline != nil {
		callStack.SetCurrentThread(callStack.ForkThread())
	}

	s.choosePath(choice.TargetPath, false)
	return true
}

// choiceTargetPath returns the full path of the content that a choice point
// leads to.
func (s *Story) choiceTargetPath(choicePoint *ChoicePoint) *Path {
	return s.absolutePath(choicePoint, NewPathFromString(choicePoint.PathStringOnChoice))
}

// popChoiceStringAndTags takes a piece of a choice's text off the evaluation
// stack, along with any tags that were written inside it.
func (s *Story) popChoiceStringAndTags(tags *[]string) string {
	text := ""
	if strVal, ok := s.state.PopEvaluationStack().(*StringValue); ok {
		text = strVal.Value
	}

	for len(s.state.EvaluationStack) > 0 {
		tag, ok := s.state.PeekEvaluationStack().(*Tag)
		if !ok {
			break
		}
		s.state.PopEvaluationStack()
		// Popped in reverse order
		*tags = append([]string{tag.Text}, *tags...)
	}
	return text
}

// processChoice turns a choice point into a choice for the player, or
// returns nil if the choice shouldn't be offered.
func (s *Story) processChoice(choicePoint *ChoicePoint) *Choice {
	showChoice := true

	// Don't create choice if choice point doesn't pass conditional
	if choicePoint.HasCondition {
		if !s.IsTruthy(s.state.PopEvaluationStack()) {
			showChoice = false
		}
	}

	startText := ""
	choiceOnlyText := ""
	tags := []string{}

	if choicePoint.HasChoiceOnlyContent {
		choiceOnlyText = s.popChoiceStringAndTags(&tags)
	}
	if choicePoint.HasStartContent {
		startText = s.popChoiceStringAndTags(&tags)
	}

	targetPath := s.choiceTargetPath(choicePoint)

	// Don't create choice if player has already read this content
	if choicePoint.OnceOnly {
		if target := s.containerAtPath(targetPath); target != nil && s.visitCountForContainer(target) > 0 {
			showChoice = false
		}
	}

	// We go through the full process of creating the choice above so that we
	// consume the content for it, since otherwise it'll be shown on the
	// output stream.
	if !showChoice {
		return nil
	}

	choice := NewChoice()
	choice.TargetPath = targetPath
	choice.SourcePath = choicePoint.GetPath().String()
	choice.IsInvisibleDefault = choicePoint.IsInvisibleDefault
	choice.Tags = tags

	// We need to capture the state of the callstack at the point where the
	// choice was generated, since after the generation of this choice we may
	// go on to pop out from a tunnel (possible if the choice was wrapped in a
	// conditional), or we may pop out from a thread, at which point that
	// thread is discarded. Fork clones the thread, gives it a new ID, but
	// without affecting the thread stack itself.
	choice.ThreadAtGeneration = s.state.GetCallStack().ForkThread()
	choice.OriginalThreadIndex = choice.ThreadAtGeneration.ThreadIndex

	// Set final text for the choice
	choice.Text = strings.TrimFunc(startText+choiceOnlyText, func(r rune) bool { return r <= ' ' })

	return choice
}

// GetCurrentChoices returns the choices that the player can pick from. It is
// empty while the story can continue.
func (s *Story) GetCurrentChoices() []*Choice {
	// Don't include invisible choices for external usage.
	choices := make([]*Choice, 0)
	for _, c := range s.state.GetCurrentChoices() {
		if !c.IsInvisibleDefault {
			c.Index = len(choices)
			choices = append(choices, c)
		}
	}
	return choices
}

// ChoosePathString moves the story to the content at a path, e.g. "knot" or
// "knot.stitch". The call stack is reset, so the story carries on from there
// as if it had been diverted.
func (s *Story) ChoosePathString(path string) error {
	p := NewPathFromString(path)
	if s.PointerAtPath(p).IsNull() {
		return fmt.Errorf("path not found: %s", path)
	}
	s.state.ForceEnd()
	s.choosePath(p, true)
	return nil
}

// ChooseChoiceIndex chooses one of the choices returned by GetCurrentChoices.
func (s *Story) ChooseChoiceIndex(index int) error {
	choices := s.GetCurrentChoices()
	if index < 0 || index >= len(choices) {
		return fmt.Errorf("choice out of range")
	}
	choice := choices[index]

	// Replace callstack with the one from the thread at the choosing point,
	// so that we can jump into the right place in the flow. This is important
	// in case the flow was forked by a new thread, which can create multiple
	// leading edges for the story, each of which has its own context.
	if choice.ThreadAtGeneration != nil {
		s.state.GetCallStack().SetCurrentThread(choice.ThreadAtGeneration)
	}

	s.choosePath(choice.TargetPath, true)
	return nil
}

// choosePath moves the story to the content at a path.
func (s *Story) choosePath(path *Path, incrementingTurnIndex bool) {
	s.state.SetChosenPath(s.PointerAtPath(path), incrementingTurnIndex)

	// Take a note of newly visited containers for read counts etc
	s.visitChangedContainersDueToDivert()
}

// visitContainer counts a visit to a container, if it wants its visits or
// its turns counted.
func (s *Story) visitContainer(container *Container, atStart bool) {
	if container.CountingAtStartOnly && !atStart {
		return
	}
	if container.VisitsShouldBeCounted {
		s.state.IncrementVisitCountForContainer(container)
	}
	if container.TurnIndexShouldBeCounted {
		s.state.RecordTurnIndexVisitToContainer(container)
	}
}

// visitChangedContainersDueToDivert counts a visit to each container that the
// story has just moved into, by comparing where it was with where it is.
func (s *Story) visitChangedContainersDueToDivert() {
	previousPointer := s.state.GetPreviousPointer()
	pointer := s.state.GetCurrentPointer()

	// Unless we're pointing *directly* at a piece of content, we don't do
	// counting here. Otherwise, the main stepping function will do the
	// counting.
	if pointer.IsNull() || pointer.Index == -1 {
		return
	}

	// First, find the previously open set of containers
	prevContainers := make(map[*Container]bool)
	if !previousPointer.IsNull() {
		prevAncestor, ok := previousPointer.Resolve().(*Container)
		if !ok {
			prevAncestor = previousPointer.Container
		}
		for prevAncestor != nil {
			prevContainers[prevAncestor] = true
			prevAncestor, _ = prevAncestor.GetParent().(*Container)
		}
	}

	// If the new object is a container itself, it will be visited
	// automatically at the next actual content step. However, we need to walk
	// up the new ancestry to see if there are more new containers
	currentChildOfContainer := pointer.Resolve()

	// Invalid pointer? May happen if attempting to divert past the end
	if currentChildOfContainer == nil {
		return
	}

	currentContainerAncestor, _ := currentChildOfContainer.GetParent().(*Container)
	allChildrenEnteredAtStart := true
	for currentContainerAncestor != nil &&
		(!prevContainers[currentContainerAncestor] || currentContainerAncestor.CountingAtStartOnly) {
		// Check whether this ancestor container is being entered at the
		// start, by checking whether the child object is the first.
		enteringAtStart := len(currentContainerAncestor.Content) > 0 &&
			currentChildOfContainer == currentContainerAncestor.Content[0] &&
			allChildrenEnteredAtStart

		// Don't count it as entering at start if we're entering random
		// somewhere within a container B that happens to be nested at index 0
		// of container A. It only counts if we're diverting directly to the
		// first leaf node.
		if !enteringAtStart {
			allChildrenEnteredAtStart = false
		}

		// Mark a visit to this container
		s.visitContainer(currentContainerAncestor, enteringAtStart)

		currentChildOfContainer = currentContainerAncestor
		currentContainerAncestor, _ = currentContainerAncestor.GetParent().(*Container)
	}
}

// visitCountForContainer returns how many times a container has been visited.
// It is an error to ask about a container that doesn't count its visits.
func (s *Story) visitCountForContainer(container *Container) int {
	if !container.VisitsShouldBeCounted {
		s.addError(fmt.Sprintf("Read count for target (%s) unknown.", container.Name()))
		return 0
	}
	return s.state.VisitCountForContainer(container)
}

// containerAtPath returns the container at a path, or nil if the path doesn't
// lead to one.
func (s *Story) containerAtPath(path *Path) *Container {
	if path == nil {
		return nil
	}
	var current RuntimeObject = s.MainContent
	for _, component := range path.Components {
		container, ok := current.(*Container)
		if !ok {
			return nil
		}
		child, err := container.ContentAtPathComponent(component)
		if err != nil {
			return nil
		}
		current = child
	}
	container, _ := current.(*Container)
	return container
}

func (s *Story) step() error {
	shouldAddToStream := true

	// Get current content
	pointer := s.state.GetCurrentPointer()
	if pointer.IsNull() {
		return nil
	}

	// Step directly to the first element of content in a container (if necessary)
	containerToEnter, _ := pointer.Resolve().(*Container)
	for containerToEnter != nil {
		// Mark container as being entered
		s.visitContainer(containerToEnter, true)

		// No content? the most we can do is step past it
		if len(containerToEnter.Content) == 0 {
			break
		}

		pointer = StartOf(containerToEnter)
		containerToEnter, _ = pointer.Resolve().(*Container)
	}
	s.state.SetCurrentPointer(pointer)

	// Is the current content object:
	//  - Normal content
	//  - Or a logic/flow statement - if so, do it
	// Stop flow if we hit a stack pop when we're unable to pop (e.g.
	// return/done statement in knot that was diverted to rather than called
	// as a function)
	currentContentObj := pointer.Resolve()
	isLogicOrFlowControl := s.PerformLogicAndFlowControl(currentContentObj)

	// Has flow been forced to end by flow control above?
	if s.state.GetCurrentPointer().IsNull() {
		return nil
	}

	if isLogicOrFlowControl {
		shouldAddToStream = false
	}

	// Choice with condition?
	if choicePoint, ok := currentContentObj.(*ChoicePoint); ok {
		if choice := s.processChoice(choicePoint); choice != nil {
			s.state.AddGeneratedChoice(choice)
		}
		currentContentObj = nil
		shouldAddToStream = false
	}

	// If the container has no content, then it will be the "content" itself,
	// but we skip over it.
	if _, ok := currentContentObj.(*Container); ok {
		shouldAddToStream = false
	}

	// Content to add to evaluation stack or the output stream
	if shouldAddToStream {
		s.addContent(currentContentObj)
	}

	// Increment the content pointer, following diverts if necessary
	if err := s.NextContent(); err != nil {
		return err
	}

	// Starting a thread should be done after the increment to the content
	// pointer, so that when returning from the thread, it returns to the
	// content after this instruction.
	if cmd, ok := currentContentObj.(*ControlCommand); ok && cmd.CommandType == CommandTypeStartThread {
		s.state.GetCallStack().PushThread()
	}

	return nil
}

// addContent puts a piece of content on the evaluation stack, if an
// expression is being evaluated, or on the output stream.
func (s *Story) addContent(content RuntimeObject) {
	// If we're pushing a variable pointer onto the evaluation stack, ensure
	// that it's specific to our current (possibly temporary) context index.
	// And make a copy of the pointer so that we're not editing the original
	// runtime object.
	if varPointer, ok := content.(*VariablePointerValue); ok && varPointer.ContextIndex() == -1 {
		contextIdx := s.state.GetCallStack().ContextForVariableNamed(varPointer.VariableName())
		content = NewVariablePointerValue(varPointer.VariableName(), contextIdx)
	}

	if s.state.GetInExpressionEvaluation() {
		s.state.PushEvaluationStack(content)
	} else {
		s.state.PushToOutputStream(content)
	}
}

// NextContent moves the instruction pointer to the next content.
func (s *Story) NextContent() error {
	// Setting previousContentObject is critical for visitChangedContainersDueToDivert
	s.state.SetPreviousPointer(s.state.GetCurrentPointer())

	// Divert step?
	if !s.state.GetDivertedPointer().IsNull() {
		s.state.SetCurrentPointer(s.state.GetDivertedPointer())
		s.state.SetDivertedPointer(NullPointer)

		// Internally uses the previous and the current pointer
		s.visitChangedContainersDueToDivert()

		// Diverted location has valid content?
		if !s.state.GetCurrentPointer().IsNull() {
			return nil
		}

		// Otherwise, if diverted location doesn't have valid content, drop
		// down and attempt to increment. This can happen if the diverted path
		// is intentionally jumping to the end of a container - e.g. a
		// Conditional that's re-joining
	}

	successfulPointerIncrement := s.IncrementContentPointer()

	// Ran out of content? Try to auto-exit from a function, or finish
	// evaluating the content of a thread
	if !successfulPointerIncrement {
		didPop := false

		switch {
		case s.state.GetCallStack().CanPopType(PushPopTypeFunction):
			// Pop from the call stack
			if err := s.state.PopCallStack(PushPopTypeFunction); err != nil {
				s.state.AddError(fmt.Sprintf("Failed to pop callstack: %v", err))
			}

			// This pop was due to dropping off the end of a function that
			// didn't return anything, so in this case, we make sure that the
			// evaluator has something to chomp on if it needs it
			if s.state.GetInExpressionEvaluation() {
				s.state.PushEvaluationStack(NewVoid())
			}
			didPop = true
		case s.state.GetCallStack().CanPopThread():
			s.state.GetCallStack().PopThread()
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
	if handler, ok := controlCommandHandlers[evalCommand.CommandType]; ok {
		handler(s, evalCommand)
	}
	return true
}

// controlCommandHandlers holds what to do for each control command. Commands
// that aren't listed do nothing.
var controlCommandHandlers = map[CommandType]func(s *Story, command *ControlCommand){
	CommandTypeEvalStart:  func(s *Story, _ *ControlCommand) { s.state.SetInExpressionEvaluation(true) },
	CommandTypeEvalEnd:    func(s *Story, _ *ControlCommand) { s.state.SetInExpressionEvaluation(false) },
	CommandTypeEvalOutput: func(s *Story, _ *ControlCommand) { s.evalOutput() },
	CommandTypeBeginString: func(s *Story, command *ControlCommand) {
		s.state.PushToOutputStream(command)
		s.state.SetInExpressionEvaluation(false)
	},
	CommandTypeEndString: func(s *Story, _ *ControlCommand) { s.endString() },
	CommandTypeDuplicate: func(s *Story, _ *ControlCommand) {
		s.state.PushEvaluationStack(s.state.PeekEvaluationStack())
	},
	CommandTypePopEvaluatedValue: func(s *Story, _ *ControlCommand) { s.state.PopEvaluationStack() },
	CommandTypePopFunction:       (*Story).popFunctionOrTunnel,
	CommandTypePopTunnel:         (*Story).popFunctionOrTunnel,
	CommandTypeChoiceCount: func(s *Story, _ *ControlCommand) {
		s.state.PushEvaluationStack(NewIntValue(len(s.state.GetGeneratedChoices())))
	},
	CommandTypeTurns: func(s *Story, _ *ControlCommand) {
		s.state.PushEvaluationStack(NewIntValue(s.state.CurrentTurnIndex + 1))
	},
	CommandTypeTurnsSince: (*Story).countForDivertTarget,
	CommandTypeReadCount:  (*Story).countForDivertTarget,
	CommandTypeRandom:     (*Story).random,
	CommandTypeSeedRandom: (*Story).seedRandom,
	CommandTypeVisitIndex: func(s *Story, _ *ControlCommand) {
		// Index, not count
		count := s.visitCountForContainer(s.state.GetCurrentPointer().Container) - 1
		s.state.PushEvaluationStack(NewIntValue(count))
	},
	CommandTypeSequenceShuffleIndex: func(s *Story, _ *ControlCommand) {
		s.state.PushEvaluationStack(NewIntValue(s.nextSequenceShuffleIndex()))
	},
	// StartThread is handled in the main step function
	CommandTypeDone: (*Story).done,
	// Force flow to end completely
	CommandTypeEnd: func(s *Story, _ *ControlCommand) { s.state.ForceEnd() },

	CommandTypeListFromInt: (*Story).listFromInt,
	CommandTypeListRange:   (*Story).listRange,
	CommandTypeListRandom:  (*Story).listRandom,
	CommandTypeBeginTag:    func(s *Story, command *ControlCommand) { s.state.PushToOutputStream(command) },
	CommandTypeEndTag:      (*Story).endTag,
}

// endTag finishes a tag that was started with BeginTag. It has two modes:
// when in string evaluation (for choices), and normal.
//
// The only way to have an EndTag in the middle of string evaluation is if
// the text for a choice is being generated, such as:
//
//   - choice # tag
//
// In that case the ink is run twice: first to generate the choice text, with
// string evaluation on, and again after the choice is chosen, when it isn't.
// Tags can't be written inside strings by hand, so in string evaluation the
// tag must be part of choice content. It is pushed onto the evaluation stack
// in the same way as the string for the choice content, where the next choice
// point picks it up.
func (s *Story) endTag(command *ControlCommand) {
	// Otherwise! Simply push EndTag, so that in the output stream we have a
	// structure of: [BeginTag, "the tag content", EndTag]
	if !s.state.InStringEvaluation() {
		s.state.PushToOutputStream(command)
		return
	}

	stream := s.state.GetOutputStream()
	var parts []string
	outputCountConsumed := 0

collect:
	for i := len(stream) - 1; i >= 0; i-- {
		outputCountConsumed++

		switch content := stream[i].(type) {
		case *ControlCommand:
			if content.CommandType != CommandTypeBeginTag {
				s.addError("Unexpected ControlCommand while extracting tag from choice")
				return
			}
			break collect
		case *StringValue:
			parts = append(parts, content.Value)
		}
	}

	// Consume the content that was produced for this string
	s.state.PopFromOutputStream(outputCountConsumed)

	// The parts were collected back to front
	var sb strings.Builder
	for i := len(parts) - 1; i >= 0; i-- {
		sb.WriteString(parts[i])
	}

	s.state.PushEvaluationStack(NewTag(cleanOutputWhitespace(sb.String())))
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

// popStatementNames describes the statement that ends each kind of call, for
// error messages.
var popStatementNames = map[PushPopType]string{
	PushPopTypeFunction: "function return statement (~ return)",
	PushPopTypeTunnel:   "tunnel onwards statement (->->)",
}

// popFunctionOrTunnel returns from a function or a tunnel.
func (s *Story) popFunctionOrTunnel(command *ControlCommand) {
	popType := PushPopTypeFunction
	var overrideTunnelReturnTarget *DivertTargetValue

	// Tunnel onwards is allowed to specify an optional override divert to go
	// to immediately after returning: ->-> target. Otherwise it leaves a void.
	if command.CommandType == CommandTypePopTunnel {
		popType = PushPopTypeTunnel
		if len(s.state.EvaluationStack) > 0 {
			switch popped := s.state.PeekEvaluationStack().(type) {
			case *DivertTargetValue:
				overrideTunnelReturnTarget = popped
				s.state.PopEvaluationStack()
			case *Void:
				s.state.PopEvaluationStack()
			}
		}
	}

	callStack := s.state.GetCallStack()
	switch {
	case s.state.TryExitFunctionEvaluationFromGame():
	case callStack.CurrentElement().Type != popType || !callStack.CanPop():
		expected := popStatementNames[callStack.CurrentElement().Type]
		if !callStack.CanPop() {
			expected = "end of flow (-> END or choice)"
		}
		s.addError(fmt.Sprintf("Found %s, when expected %s", popStatementNames[popType], expected))
	default:
		if err := s.state.PopCallStack(popType); err != nil {
			s.addError(err.Error())
			return
		}

		// Does tunnel onwards override by diverting to a new ->-> target?
		if overrideTunnelReturnTarget != nil {
			s.state.SetDivertedPointer(s.PointerAtPath(overrideTunnelReturnTarget.GetTargetPath()))
		}
	}
}

// countForDivertTarget implements TURNS_SINCE and READ_COUNT: both take a
// divert target and look up a count for the container it points at.
func (s *Story) countForDivertTarget(command *ControlCommand) {
	target := s.state.PopEvaluationStack()
	divertTarget, ok := target.(*DivertTargetValue)
	if !ok {
		extraNote := ""
		if _, isInt := target.(*IntValue); isInt {
			extraNote = ". Did you accidentally pass a read count ('knot_name') instead of a target ('-> knot_name')?"
		}
		s.addError(fmt.Sprintf("TURNS_SINCE expected a divert target (knot, stitch, label name), but saw %v%s", target, extraNote))
		return
	}

	isTurnsSince := command.CommandType == CommandTypeTurnsSince
	container := s.containerAtPath(divertTarget.GetTargetPath())

	var count int
	switch {
	case container == nil:
		// Turn count defaults to never/unknown; visit count to 0, which
		// allows entry
		if isTurnsSince {
			count = -1
		}
		s.state.AddWarning(fmt.Sprintf("Failed to find container for %s lookup at %s",
			command.CommandType, divertTarget.GetTargetPath()))
	case isTurnsSince:
		if !container.TurnIndexShouldBeCounted {
			s.addError(fmt.Sprintf("TURNS_SINCE() for target (%s) unknown.", container.Name()))
			return
		}
		count = s.state.TurnsSinceForContainer(container)
	default:
		count = s.visitCountForContainer(container)
	}

	s.state.PushEvaluationStack(NewIntValue(count))
}

// random implements RANDOM(min, max). The result depends only on the story's
// seed and on how many random numbers it has used, so a saved story carries
// on with the same numbers.
func (s *Story) random(_ *ControlCommand) {
	maxInt, maxOK := s.state.PopEvaluationStack().(*IntValue)
	minInt, minOK := s.state.PopEvaluationStack().(*IntValue)
	if !minOK {
		s.addError("Invalid value for minimum parameter of RANDOM(min, max)")
		return
	}
	if !maxOK {
		s.addError("Invalid value for maximum parameter of RANDOM(min, max)")
		return
	}

	// +1 because it's inclusive of min and max, for e.g. RANDOM(1,6) for a
	// dice roll.
	randomRange := maxInt.Value - minInt.Value + 1
	if randomRange <= 0 {
		s.addError(fmt.Sprintf("RANDOM was called with minimum as %d and maximum as %d. The maximum must be larger",
			minInt.Value, maxInt.Value))
		return
	}

	resultSeed := s.state.StorySeed + s.state.PreviousRandom
	nextRandom := newJavaRandom(resultSeed).nextPositiveInt()
	s.state.PushEvaluationStack(NewIntValue(nextRandom%randomRange + minInt.Value))

	// Next random number (rather than keeping the generator around)
	s.state.PreviousRandom++
}

// seedRandom implements SEED_RANDOM(seed).
func (s *Story) seedRandom(_ *ControlCommand) {
	seed, ok := s.state.PopEvaluationStack().(*IntValue)
	if !ok {
		s.addError("Invalid value passed to SEED_RANDOM")
		return
	}

	// Story seed affects both RANDOM and shuffle behavior
	s.state.StorySeed = seed.Value
	s.state.PreviousRandom = 0

	// SEED_RANDOM returns nothing.
	s.state.PushEvaluationStack(NewVoid())
}

// nextSequenceShuffleIndex picks the next element of a shuffled sequence.
//
// Note that this is O(n), since it re-evaluates the shuffle indices from a
// consistent seed each time.
func (s *Story) nextSequenceShuffleIndex() int {
	numElementsVal, ok := s.state.PopEvaluationStack().(*IntValue)
	if !ok {
		s.addError("expected number of elements in sequence for shuffle index")
		return 0
	}
	seqCountVal, ok := s.state.PopEvaluationStack().(*IntValue)
	if !ok || numElementsVal.Value <= 0 {
		s.addError("expected the visit count of the sequence for shuffle index")
		return 0
	}

	seqContainer := s.state.GetCurrentPointer().Container
	numElements := numElementsVal.Value
	loopIndex := seqCountVal.Value / numElements
	iterationIndex := seqCountVal.Value % numElements

	// Generate the same shuffle based on:
	//  - The hash of this container, to make sure it's consistent each time
	//    the runtime returns to the sequence
	//  - How many times the runtime has looped around this full shuffle
	sequenceHash := 0
	for _, unit := range utf16.Encode([]rune(seqContainer.GetPath().String())) {
		sequenceHash += int(unit)
	}
	random := newJavaRandom(sequenceHash + loopIndex + s.state.StorySeed)

	unpickedIndices := make([]int, numElements)
	for i := range unpickedIndices {
		unpickedIndices[i] = i
	}

	for i := 0; ; i++ {
		chosen := random.nextPositiveInt() % len(unpickedIndices)
		chosenIndex := unpickedIndices[chosen]
		unpickedIndices = append(unpickedIndices[:chosen], unpickedIndices[chosen+1:]...)

		if i == iterationIndex {
			return chosenIndex
		}
	}
}

// listFromInt makes a list of the one item that has a given value in a list
// definition, e.g. "Colors(2)". The list is empty if no item has it.
func (s *Story) listFromInt(_ *ControlCommand) {
	intVal, intOK := s.state.PopEvaluationStack().(*IntValue)
	listNameVal, nameOK := s.state.PopEvaluationStack().(*StringValue)
	if !intOK || !nameOK {
		s.addError("Passed non-integer when creating a list element from a numerical value.")
		return
	}

	definition, found := s.ListDefinitions.Lists[listNameVal.Value]
	if !found {
		s.addError("Failed to find List called " + listNameVal.Value)
		return
	}

	result := NewList()
	if item, ok := definition.ItemWithValue(intVal.Value); ok {
		result.Add(item, intVal.Value)
	}
	s.state.PushEvaluationStack(NewListValue(result))
}

// listRangeBound turns a parameter of LIST_RANGE into what
// List.ListWithSubRange takes: an int or a list.
func listRangeBound(obj RuntimeObject) (any, bool) {
	switch bound := obj.(type) {
	case *IntValue:
		return bound.Value, true
	case *ListValue:
		return bound.Value, true
	case Value:
		// Any other value is allowed, and doesn't limit the range
		return nil, true
	}
	return nil, false
}

// listRange implements LIST_RANGE(list, min, max).
func (s *Story) listRange(_ *ControlCommand) {
	maxBound, maxOK := listRangeBound(s.state.PopEvaluationStack())
	minBound, minOK := listRangeBound(s.state.PopEvaluationStack())
	targetList, listOK := s.state.PopEvaluationStack().(*ListValue)
	if !listOK || !minOK || !maxOK {
		s.addError("Expected List, minimum and maximum for LIST_RANGE")
		return
	}

	result := targetList.Value.ListWithSubRange(minBound, maxBound)
	s.state.PushEvaluationStack(NewListValue(result))
}

// listRandom implements LIST_RANDOM(list): a list of one item picked from
// the given list.
//
// The reference runtimes pick from the list in the order that their hash
// tables happen to hold the items, and so don't agree with each other. Here
// the items are taken in order of value, which is at least the same on every
// run and every machine.
func (s *Story) listRandom(_ *ControlCommand) {
	listVal, ok := s.state.PopEvaluationStack().(*ListValue)
	if !ok {
		s.addError("Expected list for LIST_RANDOM")
		return
	}

	// List was empty: return empty list
	result := NewList()
	if items := listVal.Value.orderedItems(); len(items) > 0 {
		// Generate a random index for the element to take
		resultSeed := s.state.StorySeed + s.state.PreviousRandom
		nextRandom := newJavaRandom(resultSeed).nextPositiveInt()
		randomItem := items[nextRandom%len(items)]

		// Origin list is simply the origin of the one element
		result.SetInitialOriginNames([]string{randomItem.Item.OriginName})
		result.Add(randomItem.Item, randomItem.Value)

		s.state.PreviousRandom = nextRandom
	}

	s.state.PushEvaluationStack(NewListValue(result))
}

// done implements "-> DONE": it ends the current thread, or stops the flow
// if there is no thread to end.
func (s *Story) done(_ *ControlCommand) {
	// We may exist in the context of the initial act of creating the thread,
	// or in the context of evaluating the content.
	if s.state.GetCallStack().CanPopThread() {
		s.state.GetCallStack().PopThread()
		return
	}

	// In normal flow - allow safe exit without warning
	s.state.DidSafeExit = true

	// Stop flow in current thread
	s.state.SetCurrentPointer(NullPointer)
}

func (s *Story) performDivert(divert *Divert) bool {
	if divert.IsConditional {
		// False conditional? Cancel divert
		if !s.IsTruthy(s.state.PopEvaluationStack()) {
			return true
		}
	}

	switch {
	case divert.HasVariableTarget():
		target := s.variableDivertTarget(divert.VariableDivertName)
		if target == nil {
			return true
		}
		s.state.SetDivertedPointer(s.PointerAtPath(target.GetTargetPath()))
	case divert.IsExternal:
		if err := s.callExternalFunction(divert.TargetPath.String(), divert.ExternalArgs); err != nil {
			s.addError(err.Error())
		}
		return true
	case divert.TargetPath == nil:
		return true
	default:
		s.state.SetDivertedPointer(s.PointerAtPath(s.absolutePath(divert, divert.TargetPath)))
	}

	if divert.PushesToStack {
		s.state.GetCallStack().Push(divert.StackPushType, 0, len(s.state.GetOutputStream()))
	}

	if s.state.GetDivertedPointer().IsNull() {
		s.addError("Divert resolution failed: " + divert.TargetPath.String())
	}

	return true
}

// variableDivertTarget returns the divert target held by a variable, for a
// divert such as "-> x". It records an error and returns nil if the variable
// doesn't hold one.
func (s *Story) variableDivertTarget(varName string) *DivertTargetValue {
	varContents := s.state.GetVariablesState().GetVariableWithName(varName)
	if varContents == nil {
		s.addError("Tried to divert using a target from a variable that could not be found (" + varName + ")")
		return nil
	}

	target, ok := varContents.(*DivertTargetValue)
	if !ok {
		message := "Tried to divert to a target from a variable, but the variable (" + varName +
			") didn't contain a divert target, it "
		if intContent, isInt := varContents.(*IntValue); isInt && intContent.Value == 0 {
			message += "was empty/null (the value 0)."
		} else {
			message += fmt.Sprintf("contained '%v'.", varContents)
		}
		s.addError(message)
		return nil
	}
	return target
}

func (s *Story) performVariableReference(varRef *VariableReference) bool {
	// Explicit read count value
	if varRef.PathForCount != nil {
		container := s.PointerAtPath(s.absolutePath(varRef, varRef.PathForCount)).Container
		if container == nil {
			s.addError("read count target not found: " + varRef.PathForCount.String())
			return true
		}
		s.state.PushEvaluationStack(NewIntValue(s.visitCountForContainer(container)))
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
