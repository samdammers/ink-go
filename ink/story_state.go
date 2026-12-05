package ink

import (
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"strings"
)

// StoryState represents the state of the story.
// All story state information is included here.
type StoryState struct {
	// State
	VariablesState  *VariablesState
	CallStack       *CallStack
	EvaluationStack []RuntimeObject
	DivertedPointer Pointer

	VisitCounts map[*Container]int // Pointer map, effectively identity map
	TurnIndices map[*Container]int

	CurrentTurnIndex int
	StorySeed        int
	PreviousRandom   int
	DidSafeExit      bool

	Story *Story

	CurrentFlow *Flow
	NamedFlows  map[string]*Flow

	OutputStreamDirty     bool
	OutputStreamTagsDirty bool
	CurrentErrors         []string
	CurrentWarnings       []string
}

// NewStoryState creates a new StoryState.
func NewStoryState(story *Story) *StoryState {
	ss := &StoryState{
		Story:            story,
		VisitCounts:      make(map[*Container]int),
		TurnIndices:      make(map[*Container]int),
		CurrentTurnIndex: -1,
		EvaluationStack:  make([]RuntimeObject, 0),
		NamedFlows:       make(map[string]*Flow),
	}

	// Seed random
	ss.StorySeed = rand.Intn(100) //nolint:gosec // Weak RNG is sufficient for story seed
	ss.PreviousRandom = 0

	ss.GoToStart()
	return ss
}

// defaultFlowName is the name of the flow that a story starts in.
const defaultFlowName = "DEFAULT_FLOW"

// GoToStart resets the story state to the start.
func (ss *StoryState) GoToStart() {
	// Start again in the default flow, with no others
	flow := NewFlow(defaultFlowName, ss.Story)
	ss.NamedFlows = map[string]*Flow{defaultFlowName: flow}

	if ss.VariablesState == nil {
		ss.VariablesState = NewVariablesState(flow.CallStack, ss.Story.GetListDefinitions())
		ss.VariablesState.SetVariableChangedEvent(ss.Story.variableStateDidChange)
	}
	ss.setCurrentFlow(flow)

	ss.VisitCounts = make(map[*Container]int)
	ss.TurnIndices = make(map[*Container]int)
	ss.CurrentTurnIndex = -1
}

// setCurrentFlow makes a flow the one that the story runs in. The call stack
// belongs to the flow, so everything that holds on to it has to follow.
func (ss *StoryState) setCurrentFlow(flow *Flow) {
	ss.CurrentFlow = flow
	ss.CallStack = flow.CallStack
	ss.VariablesState.CallStack = flow.CallStack

	// Cause text to be regenerated from output stream if necessary
	ss.OutputStreamDirty = true
}

// CurrentFlowName returns the name of the flow that the story is running in.
func (ss *StoryState) CurrentFlowName() string {
	return ss.CurrentFlow.Name
}

// CurrentFlowIsDefaultFlow reports whether the story is running in the flow
// that it started in.
func (ss *StoryState) CurrentFlowIsDefaultFlow() bool {
	return ss.CurrentFlow.Name == defaultFlowName
}

// AliveFlowNames returns the names of the flows that have been created with
// SwitchFlow and not removed, in alphabetical order. The default flow is not
// included.
func (ss *StoryState) AliveFlowNames() []string {
	names := make([]string, 0, len(ss.NamedFlows))
	for name := range ss.NamedFlows {
		if name != defaultFlowName {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// SwitchFlow makes the flow with the given name the current one, creating it
// if it doesn't exist yet. A new flow starts at the top of the story.
func (ss *StoryState) SwitchFlow(flowName string) error {
	if flowName == "" {
		return errors.New("must pass a non-empty string to SwitchFlow")
	}
	if flowName == ss.CurrentFlow.Name {
		return nil
	}

	flow, exists := ss.NamedFlows[flowName]
	if !exists {
		flow = NewFlow(flowName, ss.Story)
		ss.NamedFlows[flowName] = flow
	}
	ss.setCurrentFlow(flow)
	return nil
}

// SwitchToDefaultFlow returns to the flow that the story started in.
func (ss *StoryState) SwitchToDefaultFlow() {
	_ = ss.SwitchFlow(defaultFlowName)
}

// RemoveFlow discards a flow. If it is the current flow, the story returns
// to the default flow, which can't be removed.
func (ss *StoryState) RemoveFlow(flowName string) error {
	if flowName == "" {
		return errors.New("must pass a non-empty string to RemoveFlow")
	}
	if flowName == defaultFlowName {
		return errors.New("cannot destroy default flow")
	}

	// If we're currently in the flow that's being removed, switch back to default
	if ss.CurrentFlow.Name == flowName {
		ss.SwitchToDefaultFlow()
	}
	delete(ss.NamedFlows, flowName)
	return nil
}

// GetCallStack returns the current call stack.
func (ss *StoryState) GetCallStack() *CallStack {
	if ss.CurrentFlow == nil {
		return nil
	}
	return ss.CurrentFlow.CallStack
}

// GetCurrentPointer returns the current pointer.
func (ss *StoryState) GetCurrentPointer() Pointer {
	return ss.GetCallStack().CurrentElement().CurrentPointer
}

// SetCurrentPointer sets the current pointer.
func (ss *StoryState) SetCurrentPointer(p Pointer) {
	ss.GetCallStack().CurrentElement().CurrentPointer = p
}

// GetPreviousPointer returns the pointer to the content that ran before the
// current content.
func (ss *StoryState) GetPreviousPointer() Pointer {
	return ss.GetCallStack().CurrentThread().PreviousPointer
}

// SetPreviousPointer sets the previous pointer.
func (ss *StoryState) SetPreviousPointer(p Pointer) {
	ss.GetCallStack().CurrentThread().PreviousPointer = p
}

// GetDivertedPointer returns the diverted pointer.
func (ss *StoryState) GetDivertedPointer() Pointer {
	return ss.DivertedPointer
}

// SetDivertedPointer sets the diverted pointer.
func (ss *StoryState) SetDivertedPointer(p Pointer) {
	ss.DivertedPointer = p
}

// PopCallStack pops the call stack.
func (ss *StoryState) PopCallStack(popType PushPopType) error {
	if ss.GetCallStack().CurrentElement().Type == PushPopTypeFunction {
		ss.trimWhitespaceFromFunctionEnd()
	}

	// Security Check: Clean up stack after tunnels to prevent "Dirty Stack" bugs
	var heightWhenPushed int
	if popType == PushPopTypeTunnel {
		heightWhenPushed = ss.GetCallStack().CurrentElement().EvaluationStackHeightWhenPushed
	}

	err := ss.GetCallStack().Pop(popType)
	if err != nil {
		return err
	}

	// For tunnels, we forcefully clean up any debris left on the evaluation stack
	if popType == PushPopTypeTunnel {
		if len(ss.EvaluationStack) > heightWhenPushed {
			ss.EvaluationStack = ss.EvaluationStack[:heightWhenPushed]
		}
	}

	return nil
}

// TryExitFunctionEvaluationFromGame ends a function that was called from game
// code, if the story is in one. It reports whether it was.
func (ss *StoryState) TryExitFunctionEvaluationFromGame() bool {
	if !ss.GetCallStack().ElementIsEvaluateFromGame() {
		return false
	}
	ss.SetCurrentPointer(NullPointer)
	ss.DidSafeExit = true
	return true
}

// GetInExpressionEvaluation returns if we are in expression evaluation.
func (ss *StoryState) GetInExpressionEvaluation() bool {
	return ss.GetCallStack().CurrentElement().InExpressionEvaluation
}

// SetInExpressionEvaluation sets if we are in expression evaluation.
func (ss *StoryState) SetInExpressionEvaluation(active bool) {
	ss.GetCallStack().CurrentElement().InExpressionEvaluation = active
}

// PushEvaluationStack pushes an object to the evaluation stack.
func (ss *StoryState) PushEvaluationStack(obj RuntimeObject) {
	// Include metadata about the origin list for list values when they're
	// used, so that lower level functions can make use of the origin list to
	// get related items, or make comparisons with the integer values etc.
	if listValue, ok := obj.(*ListValue); ok {
		ss.resolveListOrigins(listValue.Value)
	}

	ss.EvaluationStack = append(ss.EvaluationStack, obj)
}

// resolveListOrigins looks up the list definitions that a list belongs to.
func (ss *StoryState) resolveListOrigins(list *List) {
	names := list.OriginNames()
	if names == nil {
		return
	}

	definitions := ss.Story.GetListDefinitions()
	origins := make([]*ListDefinition, 0, len(names))
	for _, name := range names {
		if def, ok := definitions.Lists[name]; ok {
			origins = append(origins, def)
		}
	}
	list.Origins = origins
}

// PopEvaluationStack pops an object from the evaluation stack.
func (ss *StoryState) PopEvaluationStack() RuntimeObject {
	if len(ss.EvaluationStack) == 0 {
		return nil
	}
	obj := ss.EvaluationStack[len(ss.EvaluationStack)-1]
	ss.EvaluationStack = ss.EvaluationStack[:len(ss.EvaluationStack)-1]
	return obj
}

// PeekEvaluationStack peeks at the top of the evaluation stack.
func (ss *StoryState) PeekEvaluationStack() RuntimeObject {
	if len(ss.EvaluationStack) == 0 {
		return nil
	}
	return ss.EvaluationStack[len(ss.EvaluationStack)-1]
}

// OutputStreamEndsInNewline reports whether the last visible thing in the
// output stream is a line break, ignoring trailing spaces.
func (ss *StoryState) OutputStreamEndsInNewline() bool {
	stream := ss.CurrentFlow.OutputStream
	for i := len(stream) - 1; i >= 0; i-- {
		switch obj := stream[i].(type) {
		case *ControlCommand: // e.g. BeginString
			return false
		case *StringValue:
			if obj.isNewline {
				return true
			}
			if obj.IsNonWhitespace() {
				return false
			}
		}
	}
	return false
}

// OutputStreamContainsContent reports whether any text has been output yet.
func (ss *StoryState) OutputStreamContainsContent() bool {
	for _, obj := range ss.CurrentFlow.OutputStream {
		if _, ok := obj.(*StringValue); ok {
			return true
		}
	}
	return false
}

// InStringEvaluation reports whether the story is part way through building
// a string, i.e. between a BeginString and its EndString.
func (ss *StoryState) InStringEvaluation() bool {
	stream := ss.CurrentFlow.OutputStream
	for i := len(stream) - 1; i >= 0; i-- {
		if cmd, ok := stream[i].(*ControlCommand); ok && cmd.CommandType == CommandTypeBeginString {
			return true
		}
	}
	return false
}

// PushToOutputStream adds content to the output stream.
//
// Text is first split so that leading and trailing line breaks are separate
// objects, e.g. "\n  hello \n" becomes "\n", "hello" and "\n". That makes it
// simple to trim whitespace and line breaks around glue and at the start and
// end of functions.
func (ss *StoryState) PushToOutputStream(obj RuntimeObject) {
	if text, ok := obj.(*StringValue); ok {
		if parts := trySplittingHeadTailWhitespace(text); parts != nil {
			for _, part := range parts {
				ss.pushToOutputStreamIndividual(part)
			}
			ss.OutputStreamDirty = true
			return
		}
	}
	ss.pushToOutputStreamIndividual(obj)
}

// trySplittingHeadTailWhitespace splits the line breaks at the start and end
// of a string into separate objects. It returns nil if there are none.
//
// At the start and end of the string, split out the new lines like so:
//
//	"  \n  \n     \n  the string \n is awesome \n     \n     "
//	    ^-----------^                           ^-------^
//
// Excess newlines are converted into single newlines, and spaces discarded.
// Outside spaces are significant and retained. "Interior" newlines within
// the main string are ignored, since this is for the purpose of gluing only.
func trySplittingHeadTailWhitespace(single *StringValue) []*StringValue {
	str := single.Value

	headFirstNewlineIdx, headLastNewlineIdx := leadingNewlineRun(str)
	tailFirstNewlineIdx, tailLastNewlineIdx := trailingNewlineRun(str)

	// No splitting to be done?
	if headFirstNewlineIdx == -1 && tailLastNewlineIdx == -1 {
		return nil
	}

	var parts []*StringValue
	innerStrStart := 0
	innerStrEnd := len(str)

	if headFirstNewlineIdx != -1 {
		if headFirstNewlineIdx > 0 {
			parts = append(parts, NewStringValue(str[:headFirstNewlineIdx]))
		}
		parts = append(parts, NewStringValue("\n"))
		innerStrStart = headLastNewlineIdx + 1
	}

	if tailLastNewlineIdx != -1 {
		innerStrEnd = tailFirstNewlineIdx
	}

	if innerStrEnd > innerStrStart {
		parts = append(parts, NewStringValue(str[innerStrStart:innerStrEnd]))
	}

	if tailLastNewlineIdx != -1 && tailFirstNewlineIdx > headLastNewlineIdx {
		parts = append(parts, NewStringValue("\n"))
		if tailLastNewlineIdx < len(str)-1 {
			parts = append(parts, NewStringValue(str[tailLastNewlineIdx+1:]))
		}
	}

	return parts
}

// leadingNewlineRun returns the positions of the first and last line break
// in the whitespace that starts str, or -1 for both if there is none.
func leadingNewlineRun(str string) (first, last int) {
	first, last = -1, -1
	for i := 0; i < len(str); i++ {
		switch str[i] {
		case '\n':
			if first == -1 {
				first = i
			}
			last = i
		case ' ', '\t':
		default:
			return first, last
		}
	}
	return first, last
}

// trailingNewlineRun returns the positions of the first and last line break
// in the whitespace that ends str, or -1 for both if there is none.
func trailingNewlineRun(str string) (first, last int) {
	first, last = -1, -1
	for i := len(str) - 1; i >= 0; i-- {
		switch str[i] {
		case '\n':
			if last == -1 {
				last = i
			}
			first = i
		case ' ', '\t':
		default:
			return first, last
		}
	}
	return first, last
}

// pushToOutputStreamIndividual adds one object to the output stream, applying
// the rules for glue and for whitespace at the start of a function.
func (ss *StoryState) pushToOutputStreamIndividual(obj RuntimeObject) {
	includeInOutput := true

	switch content := obj.(type) {
	case *Glue:
		// New glue, so chomp away any whitespace from the end of the stream
		ss.trimNewlinesFromOutputStream()
	case *StringValue:
		includeInOutput = ss.shouldOutputText(content)
	}

	if includeInOutput {
		ss.CurrentFlow.OutputStream = append(ss.CurrentFlow.OutputStream, obj)
		ss.OutputStreamDirty = true
	}
}

// shouldOutputText decides whether a piece of text belongs in the output
// stream, and tidies up the stream for it. New text is either:
//   - the text that ends the effect of glue or of the start of a function,
//   - a line break that isn't wanted because of them, or
//   - a line break that would only repeat one that is already there.
func (ss *StoryState) shouldOutputText(text *StringValue) bool {
	functionTrimIndex, glueTrimIndex := ss.outputTrimIndices()

	// Where is the most aggressive (earliest) trim point?
	trimIndex := functionTrimIndex
	if glueTrimIndex != -1 && (functionTrimIndex == -1 || glueTrimIndex < functionTrimIndex) {
		trimIndex = glueTrimIndex
	}

	// Not trimming: de-duplicate newlines, and don't ever lead with a newline
	if trimIndex == -1 {
		return !text.isNewline || (!ss.OutputStreamEndsInNewline() && ss.OutputStreamContainsContent())
	}

	// While trimming, we want to throw all newlines away,
	// whether due to glue or the start of a function
	if text.isNewline {
		return false
	}

	// Able to completely reset when normal text is pushed
	if text.IsNonWhitespace() {
		if glueTrimIndex > -1 {
			ss.removeExistingGlue()
		}
		if functionTrimIndex > -1 {
			ss.endFunctionStartTrimming()
		}
	}
	return true
}

// outputTrimIndices finds where in the output stream whitespace is being
// trimmed from: the start of the current function call and the latest glue.
// Either is -1 when it does not apply.
func (ss *StoryState) outputTrimIndices() (functionTrimIndex, glueTrimIndex int) {
	stream := ss.CurrentFlow.OutputStream

	// Where does the current function call begin?
	functionTrimIndex = -1
	if currEl := ss.GetCallStack().CurrentElement(); currEl.Type == PushPopTypeFunction {
		functionTrimIndex = currEl.FunctionStartInOutputStream
	}

	// Do 2 things:
	//  - Find latest glue
	//  - Check whether we're in the middle of string evaluation
	// If we're in string eval within the current function, we don't want to
	// trim back further than the length of the current string.
	for i := len(stream) - 1; i >= 0; i-- {
		switch o := stream[i].(type) {
		case *Glue:
			return functionTrimIndex, i
		case *ControlCommand:
			if o.CommandType == CommandTypeBeginString {
				if i >= functionTrimIndex {
					functionTrimIndex = -1
				}
				return functionTrimIndex, -1
			}
		}
	}
	return functionTrimIndex, -1
}

// endFunctionStartTrimming tells every function on the call stack that proper
// text has been seen, so trimming whitespace at their start is done.
func (ss *StoryState) endFunctionStartTrimming() {
	elements := ss.GetCallStack().Elements()
	for i := len(elements) - 1; i >= 0; i-- {
		if elements[i].Type != PushPopTypeFunction {
			break
		}
		elements[i].FunctionStartInOutputStream = -1
	}
}

// trimNewlinesFromOutputStream removes the line breaks, and the whitespace
// after them, from the end of the stream. It is what glue does to the text
// on its left.
func (ss *StoryState) trimNewlinesFromOutputStream() {
	stream := ss.CurrentFlow.OutputStream
	removeWhitespaceFrom := -1

	// Work back from the end, and try to find the point where we need to
	// start removing content: there can be whitespace or newlines, but as
	// soon as other content is hit, stop.
back:
	for i := len(stream) - 1; i >= 0; i-- {
		switch obj := stream[i].(type) {
		case *ControlCommand:
			break back
		case *StringValue:
			if obj.IsNonWhitespace() {
				break back
			}
			if obj.isNewline {
				removeWhitespaceFrom = i
			}
		}
	}

	// Remove the whitespace
	if removeWhitespaceFrom >= 0 {
		kept := stream[:removeWhitespaceFrom]
		for _, obj := range stream[removeWhitespaceFrom:] {
			if _, isText := obj.(*StringValue); !isText {
				kept = append(kept, obj)
			}
		}
		ss.CurrentFlow.OutputStream = kept
	}

	ss.OutputStreamDirty = true
}

// removeExistingGlue removes the glue at the end of the stream. Glue is only
// needed until the next real text arrives.
func (ss *StoryState) removeExistingGlue() {
	stream := ss.CurrentFlow.OutputStream
	for i := len(stream) - 1; i >= 0; i-- {
		switch stream[i].(type) {
		case *Glue:
			stream = append(stream[:i], stream[i+1:]...)
		case *ControlCommand: // e.g. BeginString
			ss.CurrentFlow.OutputStream = stream
			ss.OutputStreamDirty = true
			return
		}
	}
	ss.CurrentFlow.OutputStream = stream
	ss.OutputStreamDirty = true
}

// PopFromOutputStream removes the last count objects from the output stream.
func (ss *StoryState) PopFromOutputStream(count int) {
	stream := ss.CurrentFlow.OutputStream
	ss.CurrentFlow.OutputStream = stream[:len(stream)-count]
	ss.OutputStreamDirty = true
}

// CurrentText returns the text in the output stream, with whitespace tidied.
func (ss *StoryState) CurrentText() string {
	var sb strings.Builder
	inTag := false
	for _, obj := range ss.CurrentFlow.OutputStream {
		switch content := obj.(type) {
		case *StringValue:
			// The text of a tag isn't part of the line
			if !inTag {
				sb.WriteString(content.Value)
			}
		case *ControlCommand:
			switch content.CommandType {
			case CommandTypeBeginTag:
				inTag = true
			case CommandTypeEndTag:
				inTag = false
			}
		}
	}
	return cleanOutputWhitespace(sb.String())
}

// GetCurrentTags returns the tags of the line that Continue produced. In the
// output stream a tag is the text between a BeginTag and an EndTag command;
// stories from older compilers hold whole Tag objects instead.
func (ss *StoryState) GetCurrentTags() []string {
	tags := make([]string, 0)
	inTag := false
	var sb strings.Builder

	finishTag := func() {
		if sb.Len() > 0 {
			tags = append(tags, cleanOutputWhitespace(sb.String()))
			sb.Reset()
		}
	}

	for _, obj := range ss.CurrentFlow.OutputStream {
		switch content := obj.(type) {
		case *ControlCommand:
			switch content.CommandType {
			case CommandTypeBeginTag:
				// A tag that starts inside another ends it
				if inTag {
					finishTag()
				}
				inTag = true
			case CommandTypeEndTag:
				finishTag()
				inTag = false
			}
		case *StringValue:
			if inTag {
				sb.WriteString(content.Value)
			}
		case *Tag:
			// The text of a Tag object has its whitespace cleaned already
			if !inTag && content.Text != "" {
				tags = append(tags, content.Text)
			}
		}
	}
	finishTag()

	return tags
}

// cleanOutputWhitespace cleans inline whitespace in the following way:
//   - Removes all whitespace from the start and end of line (including just before a \n)
//   - Turns all consecutive space and tab runs into single spaces (HTML style)
func cleanOutputWhitespace(str string) string {
	var sb strings.Builder
	sb.Grow(len(str))

	currentWhitespaceStart := -1
	startOfLine := 0

	for i := 0; i < len(str); i++ {
		c := str[i]
		isInlineWhitespace := c == ' ' || c == '\t'

		if isInlineWhitespace && currentWhitespaceStart == -1 {
			currentWhitespaceStart = i
		}

		if !isInlineWhitespace {
			if c != '\n' && currentWhitespaceStart > 0 && currentWhitespaceStart != startOfLine {
				sb.WriteByte(' ')
			}
			currentWhitespaceStart = -1
		}

		if c == '\n' {
			startOfLine = i + 1
		}

		if !isInlineWhitespace {
			sb.WriteByte(c)
		}
	}

	return sb.String()
}

// trimWhitespaceFromFunctionEnd removes the whitespace and line breaks that a
// function left at the end of its output, so that calling a function inline
// doesn't break the line it is called from.
func (ss *StoryState) trimWhitespaceFromFunctionEnd() {
	functionStartPoint := max(ss.GetCallStack().CurrentElement().FunctionStartInOutputStream, 0)

	// Trim whitespace from END of function call
	stream := ss.CurrentFlow.OutputStream
	for i := len(stream) - 1; i >= functionStartPoint; i-- {
		obj := stream[i]
		if _, isCommand := obj.(*ControlCommand); isCommand {
			break
		}
		text, isText := obj.(*StringValue)
		if !isText {
			continue
		}
		if !text.isNewline && !text.isInlineWhitespace {
			break
		}
		stream = append(stream[:i], stream[i+1:]...)
		ss.OutputStreamDirty = true
	}
	ss.CurrentFlow.OutputStream = stream
}

// Copy returns an independent copy of the state. The story takes one each
// time it reaches the end of a line, so that it can look ahead to see whether
// the line really ends there and then come back.
//
// Runtime objects themselves are shared, not copied: values are never changed
// once they have been created.
func (ss *StoryState) Copy() *StoryState {
	cp := *ss

	cp.CurrentFlow = ss.CurrentFlow.Copy()
	cp.CallStack = cp.CurrentFlow.CallStack
	cp.NamedFlows = make(map[string]*Flow, len(ss.NamedFlows))
	for name, flow := range ss.NamedFlows {
		if flow == ss.CurrentFlow {
			flow = cp.CurrentFlow
		}
		cp.NamedFlows[name] = flow
	}

	cp.VariablesState = ss.VariablesState.Copy(cp.CallStack)

	cp.EvaluationStack = append([]RuntimeObject(nil), ss.EvaluationStack...)
	cp.CurrentErrors = append([]string(nil), ss.CurrentErrors...)
	cp.CurrentWarnings = append([]string(nil), ss.CurrentWarnings...)

	cp.VisitCounts = make(map[*Container]int, len(ss.VisitCounts))
	for container, count := range ss.VisitCounts {
		cp.VisitCounts[container] = count
	}
	cp.TurnIndices = make(map[*Container]int, len(ss.TurnIndices))
	for container, index := range ss.TurnIndices {
		cp.TurnIndices[container] = index
	}

	return &cp
}

// GetOutputStream returns the current flow's output stream.
func (ss *StoryState) GetOutputStream() []RuntimeObject {
	return ss.CurrentFlow.OutputStream
}

// GetGeneratedChoices returns every choice that has been generated since the
// last one was chosen, including the ones that aren't shown to the player.
func (ss *StoryState) GetGeneratedChoices() []*Choice {
	return ss.CurrentFlow.CurrentChoices
}

// CanContinue returns true if there is more content to run.
func (ss *StoryState) CanContinue() bool {
	return !ss.GetCurrentPointer().IsNull() && !ss.HasError()
}

// GetCurrentChoices returns the choices that are on offer. While the story
// can still produce text there are none, since choices always come at the end.
func (ss *StoryState) GetCurrentChoices() []*Choice {
	if ss.CanContinue() {
		return nil
	}
	return ss.CurrentFlow.CurrentChoices
}

// SetChosenPath moves the story to a new place, as the result of a choice or
// of a request from game code.
func (ss *StoryState) SetChosenPath(pointer Pointer, incrementingTurnIndex bool) {
	// Changing direction, assume we need to clear current set of choices
	ss.CurrentFlow.CurrentChoices = make([]*Choice, 0)

	if !pointer.IsNull() && pointer.Index == -1 {
		pointer.Index = 0
	}
	ss.SetCurrentPointer(pointer)

	if incrementingTurnIndex {
		ss.CurrentTurnIndex++
	}
}

// AddGeneratedChoice adds a choice.
func (ss *StoryState) AddGeneratedChoice(choice *Choice) {
	ss.CurrentFlow.CurrentChoices = append(ss.CurrentFlow.CurrentChoices, choice)
}

// AddError adds an error to the current list of errors.
func (ss *StoryState) AddError(msg string) {
	ss.CurrentErrors = append(ss.CurrentErrors, msg)
}

// AddWarning adds a warning to the current list of warnings.
func (ss *StoryState) AddWarning(msg string) {
	ss.CurrentWarnings = append(ss.CurrentWarnings, msg)
}

// HasError returns true if there are errors.
func (ss *StoryState) HasError() bool {
	return len(ss.CurrentErrors) > 0
}

// HasWarning returns true if there are warnings.
func (ss *StoryState) HasWarning() bool {
	return len(ss.CurrentWarnings) > 0
}

// GetCurrentErrors returns the list of current errors.
func (ss *StoryState) GetCurrentErrors() []string {
	return ss.CurrentErrors
}

// GetCurrentWarnings returns the list of current warnings.
func (ss *StoryState) GetCurrentWarnings() []string {
	return ss.CurrentWarnings
}

// ResetOutput resets the output stream. Choices are kept: a thread can
// generate them several lines before the story stops to offer them.
func (ss *StoryState) ResetOutput() {
	ss.CurrentFlow.OutputStream = make([]RuntimeObject, 0)
	ss.OutputStreamDirty = true
}

// SetDidSafeExit sets the safe exit flag.
func (ss *StoryState) SetDidSafeExit(didSafeExit bool) {
	ss.DidSafeExit = didSafeExit
}

// GetVariablesState returns the variables state.
func (ss *StoryState) GetVariablesState() *VariablesState {
	return ss.VariablesState
}

// VisitCountAtPathString returns how many times the knot, stitch or labeled
// content at a path, such as "knot.stitch", has been visited. It is an error
// if there is no such content. The count is only kept for content that the
// story itself reads the count of, unless the story was compiled to count
// all visits (inklecate -c).
func (ss *StoryState) VisitCountAtPathString(pathString string) (int, error) {
	container := ss.Story.containerAtPath(NewPathFromString(pathString))
	if container == nil {
		return 0, fmt.Errorf("content not found at path: %s", pathString)
	}
	return ss.VisitCountForContainer(container), nil
}

// StartFunctionEvaluationFromGame prepares the state to run an ink function
// that game code has asked for: it is pushed on the call stack with a marker,
// so that the story stops when the function is done.
func (ss *StoryState) StartFunctionEvaluationFromGame(funcContainer *Container, arguments []any) error {
	ss.GetCallStack().Push(PushPopTypeFunctionEvaluationFromGame, len(ss.EvaluationStack), 0)
	ss.GetCallStack().CurrentElement().CurrentPointer = StartOf(funcContainer)

	return ss.PassArgumentsToEvaluationStack(arguments)
}

// PassArgumentsToEvaluationStack puts the arguments of an ink function on
// the evaluation stack, where the function expects to find them.
func (ss *StoryState) PassArgumentsToEvaluationStack(arguments []any) error {
	for _, argument := range arguments {
		value := CreateValue(argument)
		if value == nil {
			return fmt.Errorf("ink arguments must be int, float, string, bool or *List. Argument was %T", argument)
		}
		ss.PushEvaluationStack(value)
	}
	return nil
}

// CompleteFunctionEvaluationFromGame finishes an ink function that was
// started with StartFunctionEvaluationFromGame and returns what it returned,
// as a plain Go value, or nil if it returned nothing.
func (ss *StoryState) CompleteFunctionEvaluationFromGame() (any, error) {
	callStack := ss.GetCallStack()
	if !callStack.ElementIsEvaluateFromGame() {
		return nil, storyErrorf("Expected external function evaluation to be complete")
	}
	originalEvaluationStackHeight := callStack.CurrentElement().EvaluationStackHeightWhenPushed

	// Do we have a returned value? Potentially pop multiple values off the
	// stack, in case we need to clean up after ourselves (e.g. caller of
	// EvaluateFunction may have passed too many arguments, and we currently
	// have no way to check for that)
	var returnedObj RuntimeObject
	for len(ss.EvaluationStack) > originalEvaluationStackHeight {
		poppedObj := ss.PopEvaluationStack()
		if returnedObj == nil {
			returnedObj = poppedObj
		}
	}

	// Finally, pop the external function evaluation
	if err := callStack.Pop(PushPopTypeFunctionEvaluationFromGame); err != nil {
		return nil, err
	}

	// What did we get back? Divert targets are returned as the text of their
	// path; other values as their own type.
	switch returned := returnedObj.(type) {
	case *DivertTargetValue:
		return returned.GetTargetPath().String(), nil
	case Value:
		return returned.GetValueObject(), nil
	}
	return nil, nil
}

// VisitCountForContainer returns the visit count for a container.
func (ss *StoryState) VisitCountForContainer(container *Container) int {
	if count, ok := ss.VisitCounts[container]; ok {
		return count
	}
	return 0
}

// IncrementVisitCountForContainer increments the visit count for a container.
func (ss *StoryState) IncrementVisitCountForContainer(container *Container) {
	count := 0
	if c, ok := ss.VisitCounts[container]; ok {
		count = c
	}
	count++
	ss.VisitCounts[container] = count
}

// RecordTurnIndexVisitToContainer records the turn index visit to a container.
func (ss *StoryState) RecordTurnIndexVisitToContainer(container *Container) {
	ss.TurnIndices[container] = ss.CurrentTurnIndex
}

// TurnsSinceForContainer returns the number of turns since the container was
// last visited, or -1 if it never was.
func (ss *StoryState) TurnsSinceForContainer(container *Container) int {
	if index, ok := ss.TurnIndices[container]; ok {
		return ss.CurrentTurnIndex - index
	}
	return -1
}

// ForceEnd ends the story immediately, e.g. after an error in its content.
func (ss *StoryState) ForceEnd() {
	ss.GetCallStack().Reset()
	ss.CurrentFlow.CurrentChoices = make([]*Choice, 0)
	ss.SetCurrentPointer(NullPointer)
	ss.SetPreviousPointer(NullPointer)
	ss.DidSafeExit = true
}

// ToJSON saves the state of the story as JSON. It is the same as
// Story.ToJSON.
func (ss *StoryState) ToJSON() (string, error) {
	return ss.Story.ToJSON()
}

// LoadJSON restores a state that was saved with ToJSON. It is the same as
// Story.LoadState.
func (ss *StoryState) LoadJSON(jsonStr string) error {
	return ss.Story.LoadState(jsonStr)
}
