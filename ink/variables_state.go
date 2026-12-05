package ink

import (
	"errors"
	"fmt"
	"sort"
)

// VariableChangedFunc is a callback for variable changes.
type VariableChangedFunc func(variableName string, newValue RuntimeObject)

// VariablesState encompasses all the global variables in an ink Story.
type VariablesState struct {
	GlobalVariables        map[string]RuntimeObject
	DefaultGlobalVariables map[string]RuntimeObject
	CallStack              *CallStack
	ListDefsOrigin         *ListDefinitionsOrigin
	Patch                  *StatePatch

	batchObservingVariableChanges bool
	changedVariablesForBatchObs   map[string]struct{}
	variableChangedEvent          VariableChangedFunc
}

// NewVariablesState creates a new VariablesState.
func NewVariablesState(callStack *CallStack, listDefsOrigin *ListDefinitionsOrigin) *VariablesState {
	return &VariablesState{
		GlobalVariables: make(map[string]RuntimeObject),
		CallStack:       callStack,
		ListDefsOrigin:  listDefsOrigin,
	}
}

// SetCallStack sets the call stack.
func (vs *VariablesState) SetCallStack(callStack *CallStack) {
	vs.CallStack = callStack
}

// Assign assigns a value to a variable, handling global/temporary and pointers.
func (vs *VariablesState) Assign(varAss *VariableAssignment, value RuntimeObject) error {
	name := varAss.VariableName()
	contextIndex := -1
	setGlobal := false

	if varAss.IsNewDeclaration() {
		setGlobal = varAss.IsGlobal()
	} else {
		// A re-assignment is to a global only if a global of that name
		// exists; otherwise it is to a temporary variable, however the
		// assignment was written.
		setGlobal = vs.GlobalVariableExistsWithName(name)
	}

	// Constructing new variable pointer reference
	if varAss.IsNewDeclaration() {
		if varPtr, ok := value.(*VariablePointerValue); ok {
			fullyResolved, err := vs.ResolveVariablePointer(varPtr)
			if err != nil {
				return err
			}
			value = fullyResolved
		}
	} else {
		// Assign to existing variable pointer?
		var existingPointer *VariablePointerValue
		for {
			obj := vs.GetRawVariableWithName(name, contextIndex)
			existingPointer, _ = obj.(*VariablePointerValue)

			if existingPointer != nil {
				name = existingPointer.VariableName()
				contextIndex = existingPointer.ContextIndex()
				setGlobal = (contextIndex == 0)
			} else {
				break
			}
			// Safe check for infinite loop?
		}
	}

	if setGlobal {
		vs.SetGlobal(name, value)
	} else {
		return vs.CallStack.SetTemporaryVariable(name, value, varAss.IsNewDeclaration(), contextIndex)
	}
	return nil
}

// SetGlobal sets a global variable.
func (vs *VariablesState) SetGlobal(name string, value RuntimeObject) {
	oldValue, exists := vs.GlobalVariables[name]

	retainListOriginsForAssignment(oldValue, value)

	vs.GlobalVariables[name] = value

	if vs.variableChangedEvent == nil || (exists && oldValue == value) {
		return
	}

	// While the story is running, the changes are collected and reported
	// when it stops. Otherwise, e.g. for a change made by game code, they are
	// reported straight away.
	if vs.batchObservingVariableChanges {
		if vs.changedVariablesForBatchObs != nil {
			vs.changedVariablesForBatchObs[name] = struct{}{}
		}
		return
	}
	vs.variableChangedEvent(name, value)
}

// SetVariableChangedEvent sets the function that is told when a global
// variable is given a new value.
func (vs *VariablesState) SetVariableChangedEvent(event VariableChangedFunc) {
	vs.variableChangedEvent = event
}

// SetBatchObservingVariableChanges starts or stops collecting the changes to
// global variables. When it stops, the variable changed event is called once
// for each variable that changed in the meantime, with its latest value.
func (vs *VariablesState) SetBatchObservingVariableChanges(batch bool) {
	vs.batchObservingVariableChanges = batch
	if batch {
		vs.changedVariablesForBatchObs = make(map[string]struct{})
		return
	}

	// Finished observing variables in a batch - now send notifications for
	// changed variables all in one go.
	changed := make([]string, 0, len(vs.changedVariablesForBatchObs))
	for name := range vs.changedVariablesForBatchObs {
		changed = append(changed, name)
	}
	vs.changedVariablesForBatchObs = nil

	if vs.variableChangedEvent == nil {
		return
	}
	sort.Strings(changed)
	for _, name := range changed {
		vs.variableChangedEvent(name, vs.GlobalVariables[name])
	}
}

// GetVariableWithName gets a variable value.
func (vs *VariablesState) GetVariableWithName(name string) RuntimeObject {
	return vs.GetVariableWithNameContext(name, -1)
}

// GetVariableWithNameContext gets a variable value with a specific callstack context.
func (vs *VariablesState) GetVariableWithNameContext(name string, contextIndex int) RuntimeObject {
	varValue := vs.GetRawVariableWithName(name, contextIndex)

	if varPtr, ok := varValue.(*VariablePointerValue); ok {
		resolved, _ := vs.ResolveVariablePointer(varPtr)
		return resolved
	}

	return varValue
}

// GetRawVariableWithName gets the raw object (potentially a pointer).
func (vs *VariablesState) GetRawVariableWithName(name string, contextIndex int) RuntimeObject {
	// 1. Context / Temp variables (Local Scope)
	varValue := vs.CallStack.GetTemporaryVariableWithName(name, contextIndex)
	if varValue != nil {
		return varValue
	}

	// 2. Globals (if allowed)
	if contextIndex == 0 || contextIndex == -1 {
		if vs.Patch != nil {
			if val, ok := vs.Patch.GetGlobals()[name]; ok {
				return val
			}
		}

		if val, ok := vs.GlobalVariables[name]; ok {
			return val
		}

		// The name of a list item, e.g. "KNOW_ALIEN_REPORT" or "gameState.KNOW_ALIEN_REPORT",
		// reads as a list that holds just that item.
		if vs.ListDefsOrigin != nil {
			if listItemValue := vs.ListDefsOrigin.FindSingleItemListWithName(name); listItemValue != nil {
				return listItemValue
			}
		}
	}

	return nil
}

// GlobalVariableExistsWithName checks if a global variable exists.
func (vs *VariablesState) GlobalVariableExistsWithName(name string) bool {
	_, ok := vs.GlobalVariables[name]
	// TODO: Check patches?
	return ok
}

// ResolveVariablePointer resolves a pointer to the target value.
func (vs *VariablesState) ResolveVariablePointer(varPtr *VariablePointerValue) (*VariablePointerValue, error) {
	contextIndex := varPtr.ContextIndex()

	if contextIndex == -1 {
		contextIndex = vs.GetContextIndexOfVariableNamed(varPtr.VariableName())
	}

	value := vs.GetRawVariableWithName(varPtr.VariableName(), contextIndex)

	if nextPtr, ok := value.(*VariablePointerValue); ok {
		return vs.ResolveVariablePointer(nextPtr)
	}

	// Ensure we store the context index
	return NewVariablePointerValue(varPtr.VariableName(), contextIndex), nil
}

// GetContextIndexOfVariableNamed returns the context index (0 for global, 1+ for stack).
func (vs *VariablesState) GetContextIndexOfVariableNamed(name string) int {
	if vs.GlobalVariableExistsWithName(name) {
		return 0
	}
	return vs.CallStack.ContextForVariableNamed(name)
}

// Copy creates a copy of the variables that uses another callstack for its
// temporary variables. The values themselves are shared: they are never
// changed once created, only replaced.
func (vs *VariablesState) Copy(newCallStack *CallStack) *VariablesState {
	cp := NewVariablesState(newCallStack, vs.ListDefsOrigin)
	for k, v := range vs.GlobalVariables {
		cp.GlobalVariables[k] = v
	}
	cp.DefaultGlobalVariables = vs.DefaultGlobalVariables
	cp.Patch = vs.Patch
	cp.variableChangedEvent = vs.variableChangedEvent
	cp.batchObservingVariableChanges = vs.batchObservingVariableChanges
	if vs.changedVariablesForBatchObs != nil {
		cp.changedVariablesForBatchObs = make(map[string]struct{}, len(vs.changedVariablesForBatchObs))
		for k := range vs.changedVariablesForBatchObs {
			cp.changedVariablesForBatchObs[k] = struct{}{}
		}
	}
	return cp
}

// Get returns the value of a global variable as a plain Go value: an int,
// float64, bool or string, a *List for a list or a *Path for a divert target.
// It returns nil if there is no global variable with that name.
func (vs *VariablesState) Get(name string) any {
	obj, ok := vs.GlobalVariables[name]
	if !ok {
		obj, ok = vs.DefaultGlobalVariables[name]
	}
	if !ok {
		return nil
	}
	if val, isValue := obj.(Value); isValue {
		return val.GetValueObject()
	}
	return nil
}

// Set assigns a new value to a global variable from game code. The variable
// must have been declared in the story, and the value must be an int, float,
// bool or string (or a *List or *Path).
func (vs *VariablesState) Set(name string, value any) error {
	if _, declared := vs.GlobalVariables[name]; !declared {
		if _, declared = vs.DefaultGlobalVariables[name]; !declared {
			return storyErrorf("Cannot assign to a variable (%s) that hasn't been declared in the story", name)
		}
	}

	val := CreateValue(value)
	if val == nil {
		if value == nil {
			return errors.New("cannot pass nil to VariablesState")
		}
		return fmt.Errorf("invalid value passed to VariablesState: %v", value)
	}

	vs.SetGlobal(name, val)
	return nil
}
