package ink

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// NativeFunctionCall represents a built-in operator or function, such as
// "+", "==" or "FLOOR".
type NativeFunctionCall struct {
	*BaseRuntimeObject
	Name               string
	NumberOfParameters int
}

// Names of the native functions, as they appear in compiled ink JSON.
const (
	NativeFunctionCallAdd                 = "+"
	NativeFunctionCallSubtract            = "-"
	NativeFunctionCallDivide              = "/"
	NativeFunctionCallMultiply            = "*"
	NativeFunctionCallMod                 = "%"
	NativeFunctionCallNegate              = "_"
	NativeFunctionCallEqual               = "=="
	NativeFunctionCallGreater             = ">"
	NativeFunctionCallLess                = "<"
	NativeFunctionCallGreaterThanOrEquals = ">="
	NativeFunctionCallLessThanOrEquals    = "<="
	NativeFunctionCallNotEquals           = "!="
	NativeFunctionCallNot                 = "!"
	NativeFunctionCallAnd                 = "&&"
	NativeFunctionCallOr                  = "||"
	NativeFunctionCallMin                 = "MIN"
	NativeFunctionCallMax                 = "MAX"
	NativeFunctionCallPow                 = "POW"
	NativeFunctionCallFloor               = "FLOOR"
	NativeFunctionCallCeiling             = "CEILING"
	NativeFunctionCallInt                 = "INT"
	NativeFunctionCallFloat               = "FLOAT"
	NativeFunctionCallListIntersect       = "^"
	NativeFunctionCallListHas             = "?"
	NativeFunctionCallListHasnt           = "!?"
	NativeFunctionCallListMin             = "LIST_MIN"
	NativeFunctionCallListMax             = "LIST_MAX"
	NativeFunctionCallListAll             = "LIST_ALL"
	NativeFunctionCallListCount           = "LIST_COUNT"
	NativeFunctionCallListValue           = "LIST_VALUE"
	NativeFunctionCallListInvert          = "LIST_INVERT"
)

// errDivideByZero is returned for integer division or modulo by zero.
var errDivideByZero = errors.New("division by zero")

// nativeFunction is the definition of an operator: how many parameters it
// takes and how it is evaluated for each type that supports it. Each
// operation is a func(a, b T) (any, error) or a func(a T) (any, error) and its
// result is turned back into a Value with CreateValue.
type nativeFunction struct {
	numberOfParameters int
	ops                map[ValueType]any
}

var nativeFunctions = buildNativeFunctions()

func buildNativeFunctions() map[string]*nativeFunction {
	funcs := make(map[string]*nativeFunction)
	add := func(name string, params int, valType ValueType, op any) {
		f, ok := funcs[name]
		if !ok {
			f = &nativeFunction{numberOfParameters: params, ops: make(map[ValueType]any)}
			funcs[name] = f
		}
		f.ops[valType] = op
	}

	addIntOps(add)
	addFloatOps(add)
	addStringOps(add)
	addListOps(add)

	// Special case: the only operations you can do on divert target values
	add(NativeFunctionCallEqual, 2, ValueTypeDivertTarget, func(a, b *Path) (any, error) { return a.Equals(b), nil })
	add(NativeFunctionCallNotEquals, 2, ValueTypeDivertTarget, func(a, b *Path) (any, error) { return !a.Equals(b), nil })

	return funcs
}

type addNativeOp func(name string, params int, valType ValueType, op any)

func addIntOps(add addNativeOp) {
	binary := func(name string, op func(a, b int) (any, error)) { add(name, 2, ValueTypeInt, op) }
	unary := func(name string, op func(a int) (any, error)) { add(name, 1, ValueTypeInt, op) }
	identity := func(a int) (any, error) { return a, nil }

	binary(NativeFunctionCallAdd, func(a, b int) (any, error) { return wrapInt32(a + b), nil })
	binary(NativeFunctionCallSubtract, func(a, b int) (any, error) { return wrapInt32(a - b), nil })
	binary(NativeFunctionCallMultiply, func(a, b int) (any, error) { return wrapInt32(a * b), nil })
	binary(NativeFunctionCallDivide, func(a, b int) (any, error) {
		if b == 0 {
			return nil, errDivideByZero
		}
		return wrapInt32(a / b), nil
	})
	binary(NativeFunctionCallMod, func(a, b int) (any, error) {
		if b == 0 {
			return nil, errDivideByZero
		}
		return a % b, nil
	})
	unary(NativeFunctionCallNegate, func(a int) (any, error) { return wrapInt32(-a), nil })

	binary(NativeFunctionCallEqual, func(a, b int) (any, error) { return a == b, nil })
	binary(NativeFunctionCallGreater, func(a, b int) (any, error) { return a > b, nil })
	binary(NativeFunctionCallLess, func(a, b int) (any, error) { return a < b, nil })
	binary(NativeFunctionCallGreaterThanOrEquals, func(a, b int) (any, error) { return a >= b, nil })
	binary(NativeFunctionCallLessThanOrEquals, func(a, b int) (any, error) { return a <= b, nil })
	binary(NativeFunctionCallNotEquals, func(a, b int) (any, error) { return a != b, nil })
	unary(NativeFunctionCallNot, func(a int) (any, error) { return a == 0, nil })

	binary(NativeFunctionCallAnd, func(a, b int) (any, error) { return a != 0 && b != 0, nil })
	binary(NativeFunctionCallOr, func(a, b int) (any, error) { return a != 0 || b != 0, nil })

	binary(NativeFunctionCallMax, func(a, b int) (any, error) { return max(a, b), nil })
	binary(NativeFunctionCallMin, func(a, b int) (any, error) { return min(a, b), nil })

	// Have to cast to float since you could do POW(2, -1)
	binary(NativeFunctionCallPow, func(a, b int) (any, error) {
		return float32(math.Pow(float64(a), float64(b))), nil
	})
	unary(NativeFunctionCallFloor, identity)
	unary(NativeFunctionCallCeiling, identity)
	unary(NativeFunctionCallInt, identity)
	unary(NativeFunctionCallFloat, func(a int) (any, error) { return float32(a), nil })
}

func addFloatOps(add addNativeOp) {
	binary := func(name string, op func(a, b float32) (any, error)) { add(name, 2, ValueTypeFloat, op) }
	unary := func(name string, op func(a float32) (any, error)) { add(name, 1, ValueTypeFloat, op) }

	binary(NativeFunctionCallAdd, func(a, b float32) (any, error) { return a + b, nil })
	binary(NativeFunctionCallSubtract, func(a, b float32) (any, error) { return a - b, nil })
	binary(NativeFunctionCallMultiply, func(a, b float32) (any, error) { return a * b, nil })
	binary(NativeFunctionCallDivide, func(a, b float32) (any, error) { return a / b, nil })
	binary(NativeFunctionCallMod, func(a, b float32) (any, error) {
		return float32(math.Mod(float64(a), float64(b))), nil
	})
	unary(NativeFunctionCallNegate, func(a float32) (any, error) { return -a, nil })

	binary(NativeFunctionCallEqual, func(a, b float32) (any, error) { return a == b, nil })
	binary(NativeFunctionCallGreater, func(a, b float32) (any, error) { return a > b, nil })
	binary(NativeFunctionCallLess, func(a, b float32) (any, error) { return a < b, nil })
	binary(NativeFunctionCallGreaterThanOrEquals, func(a, b float32) (any, error) { return a >= b, nil })
	binary(NativeFunctionCallLessThanOrEquals, func(a, b float32) (any, error) { return a <= b, nil })
	binary(NativeFunctionCallNotEquals, func(a, b float32) (any, error) { return a != b, nil })
	unary(NativeFunctionCallNot, func(a float32) (any, error) { return a == 0, nil })

	binary(NativeFunctionCallAnd, func(a, b float32) (any, error) { return a != 0 && b != 0, nil })
	binary(NativeFunctionCallOr, func(a, b float32) (any, error) { return a != 0 || b != 0, nil })

	binary(NativeFunctionCallMax, func(a, b float32) (any, error) { return max(a, b), nil })
	binary(NativeFunctionCallMin, func(a, b float32) (any, error) { return min(a, b), nil })

	binary(NativeFunctionCallPow, func(a, b float32) (any, error) {
		return float32(math.Pow(float64(a), float64(b))), nil
	})
	unary(NativeFunctionCallFloor, func(a float32) (any, error) { return float32(math.Floor(float64(a))), nil })
	unary(NativeFunctionCallCeiling, func(a float32) (any, error) { return float32(math.Ceil(float64(a))), nil })
	unary(NativeFunctionCallInt, func(a float32) (any, error) { return floatToInt(float64(a)), nil })
	unary(NativeFunctionCallFloat, func(a float32) (any, error) { return a, nil })
}

func addStringOps(add addNativeOp) {
	binary := func(name string, op func(a, b string) (any, error)) { add(name, 2, ValueTypeString, op) }

	binary(NativeFunctionCallAdd, func(a, b string) (any, error) { return a + b, nil })
	binary(NativeFunctionCallEqual, func(a, b string) (any, error) { return a == b, nil })
	binary(NativeFunctionCallNotEquals, func(a, b string) (any, error) { return a != b, nil })
	binary(NativeFunctionCallListHas, func(a, b string) (any, error) { return strings.Contains(a, b), nil })
	binary(NativeFunctionCallListHasnt, func(a, b string) (any, error) { return !strings.Contains(a, b), nil })
}

func addListOps(add addNativeOp) {
	binary := func(name string, op func(a, b *List) (any, error)) { add(name, 2, ValueTypeList, op) }
	unary := func(name string, op func(a *List) (any, error)) { add(name, 1, ValueTypeList, op) }

	binary(NativeFunctionCallAdd, func(a, b *List) (any, error) { return a.Union(b), nil })
	binary(NativeFunctionCallSubtract, func(a, b *List) (any, error) { return a.Subtract(b), nil })
	binary(NativeFunctionCallListHas, func(a, b *List) (any, error) { return a.ContainsList(b), nil })
	binary(NativeFunctionCallListHasnt, func(a, b *List) (any, error) { return !a.ContainsList(b), nil })
	binary(NativeFunctionCallListIntersect, func(a, b *List) (any, error) { return a.Intersect(b), nil })

	binary(NativeFunctionCallEqual, func(a, b *List) (any, error) { return a.Equals(b), nil })
	binary(NativeFunctionCallGreater, func(a, b *List) (any, error) { return a.Count() > 0 && a.GreaterThan(b), nil })
	binary(NativeFunctionCallLess, func(a, b *List) (any, error) { return a.LessThan(b), nil })
	binary(NativeFunctionCallGreaterThanOrEquals, func(a, b *List) (any, error) {
		return a.Count() > 0 && a.GreaterThanOrEquals(b), nil
	})
	binary(NativeFunctionCallLessThanOrEquals, func(a, b *List) (any, error) {
		return a.Count() > 0 && a.LessThanOrEquals(b), nil
	})
	binary(NativeFunctionCallNotEquals, func(a, b *List) (any, error) { return !a.Equals(b), nil })

	binary(NativeFunctionCallAnd, func(a, b *List) (any, error) { return a.Count() > 0 && b.Count() > 0, nil })
	binary(NativeFunctionCallOr, func(a, b *List) (any, error) { return a.Count() > 0 || b.Count() > 0, nil })

	unary(NativeFunctionCallNot, func(a *List) (any, error) { return a.Count() == 0, nil })

	unary(NativeFunctionCallListInvert, func(a *List) (any, error) { return a.Inverse(), nil })
	unary(NativeFunctionCallListAll, func(a *List) (any, error) { return a.All(), nil })
	unary(NativeFunctionCallListMin, func(a *List) (any, error) { return a.MinAsList(), nil })
	unary(NativeFunctionCallListMax, func(a *List) (any, error) { return a.MaxAsList(), nil })
	unary(NativeFunctionCallListCount, func(a *List) (any, error) { return a.Count(), nil })
	unary(NativeFunctionCallListValue, func(a *List) (any, error) {
		_, maxValue := a.MaxItem()
		return maxValue, nil
	})
}

// NativeFunctionCallExists reports whether name is a native function.
func NativeFunctionCallExists(name string) bool {
	_, ok := nativeFunctions[name]
	return ok
}

// NewNativeFunctionCall creates a new NativeFunctionCall.
func NewNativeFunctionCall(name string) *NativeFunctionCall {
	return &NativeFunctionCall{
		BaseRuntimeObject:  NewBaseRuntimeObject(),
		Name:               name,
		NumberOfParameters: NativeFunctionCallNumberOfParameters(name),
	}
}

// NativeFunctionCallNumberOfParameters returns the number of parameters that
// a native function takes, or 0 if there is no function with that name.
func NativeFunctionCallNumberOfParameters(name string) int {
	if f, ok := nativeFunctions[name]; ok {
		return f.numberOfParameters
	}
	return 0
}

// String returns a debug representation.
func (n *NativeFunctionCall) String() string {
	return "Native '" + n.Name + "'"
}

// Call executes the native function with the given parameters.
//
// Parameters of different types are first coerced to a single type. A problem
// with the story content, such as an operator that isn't defined for a type,
// is returned as a *StoryException.
func (n *NativeFunctionCall) Call(parameters []RuntimeObject) (RuntimeObject, error) {
	def, ok := nativeFunctions[n.Name]
	if !ok {
		return nil, fmt.Errorf("unknown native function '%s'", n.Name)
	}
	if def.numberOfParameters != len(parameters) {
		return nil, errors.New("unexpected number of parameters")
	}

	hasList := false
	values := make([]Value, len(parameters))
	for i, p := range parameters {
		if _, isVoid := p.(*Void); isVoid {
			return nil, storyErrorf("Attempting to perform %s on a void value. "+
				"Did you forget to 'return' a value from a function you called here?", n.Name)
		}
		val, isValue := p.(Value)
		if !isValue {
			return nil, fmt.Errorf("can't perform %s on %T: it isn't a value", n.Name, p)
		}
		if _, isList := p.(*ListValue); isList {
			hasList = true
		}
		values[i] = val
	}

	// Binary operations on lists are treated outside of the standard
	// coercion rules
	if len(values) == 2 && hasList {
		return n.callBinaryListOperation(def, values)
	}

	coerced, err := coerceValuesToSingleType(values)
	if err != nil {
		return nil, err
	}
	return n.callType(def, coerced)
}

func (n *NativeFunctionCall) callBinaryListOperation(def *nativeFunction, values []Value) (RuntimeObject, error) {
	v1, v2 := values[0], values[1]

	// List-Int addition/subtraction returns a List (e.g. "alpha" + 1 = "beta")
	if n.Name == NativeFunctionCallAdd || n.Name == NativeFunctionCallSubtract {
		if listVal, ok := v1.(*ListValue); ok {
			if intVal, ok := v2.(*IntValue); ok {
				return n.callListIncrementOperation(def, listVal, intVal)
			}
		}
	}

	// And/or with any other type requires coercion to bool
	if (n.Name == NativeFunctionCallAnd || n.Name == NativeFunctionCallOr) &&
		(v1.GetValueType() != ValueTypeList || v2.GetValueType() != ValueTypeList) {
		if n.Name == NativeFunctionCallAnd {
			return NewBoolValue(v1.IsTruthy() && v2.IsTruthy()), nil
		}
		return NewBoolValue(v1.IsTruthy() || v2.IsTruthy()), nil
	}

	// Normal (list • list) operation
	if v1.GetValueType() == ValueTypeList && v2.GetValueType() == ValueTypeList {
		return n.callType(def, values)
	}

	return nil, storyErrorf("Can not call use '%s' operation on %v and %v", n.Name, v1.GetValueType(), v2.GetValueType())
}

func (n *NativeFunctionCall) callListIncrementOperation(def *nativeFunction, listVal *ListValue, intVal *IntValue) (RuntimeObject, error) {
	intOp, _ := def.ops[ValueTypeInt].(func(a, b int) (any, error))
	result := NewList()

	for item, itemValue := range listVal.Value.Items {
		// Find + or - operation
		target, err := intOp(itemValue, intVal.Value)
		if err != nil {
			return nil, err
		}
		targetInt, _ := target.(int)

		// Find this item's origin (linear search should be ok, should be short)
		for _, origin := range listVal.Value.Origins {
			if origin.Name != item.OriginName {
				continue
			}
			if incremented, found := origin.ItemWithValue(targetInt); found {
				result.Add(incremented, targetInt)
			}
			break
		}
	}

	return NewListValue(result), nil
}

func (n *NativeFunctionCall) callType(def *nativeFunction, params []Value) (RuntimeObject, error) {
	valType := params[0].GetValueType()

	op, ok := def.ops[valType]
	if !ok {
		return nil, storyErrorf("Cannot perform operation '%s' on %v", n.Name, valType)
	}

	var result any
	var err error
	switch valType {
	case ValueTypeInt:
		result, err = invokeOp(op, params, func(v Value) int { return v.(*IntValue).Value })
	case ValueTypeFloat:
		// ink floats are 32 bit
		result, err = invokeOp(op, params, func(v Value) float32 { return float32(v.(*FloatValue).Value) })
	case ValueTypeString:
		result, err = invokeOp(op, params, func(v Value) string { return v.(*StringValue).Value })
	case ValueTypeList:
		result, err = invokeOp(op, params, func(v Value) *List { return v.(*ListValue).Value })
	case ValueTypeDivertTarget:
		result, err = invokeOp(op, params, func(v Value) *Path { return v.(*DivertTargetValue).TargetPath })
	default:
		return nil, storyErrorf("Cannot perform operation '%s' on %v", n.Name, valType)
	}
	if err != nil {
		return nil, err
	}

	return CreateValue(result), nil
}

// invokeOp unwraps the parameters and calls a unary or binary operation.
func invokeOp[T any](op any, params []Value, unwrap func(Value) T) (any, error) {
	switch f := op.(type) {
	case func(a, b T) (any, error):
		if len(params) == 2 {
			return f(unwrap(params[0]), unwrap(params[1]))
		}
	case func(a T) (any, error):
		if len(params) == 1 {
			return f(unwrap(params[0]))
		}
	}
	return nil, fmt.Errorf("unexpected number of parameters to NativeFunctionCall: %d", len(params))
}

// coerceValuesToSingleType casts all the parameters to the "largest" of
// their types, e.g. an int and a float become two floats.
func coerceValuesToSingleType(parametersIn []Value) ([]Value, error) {
	valType := ValueTypeInt
	var specialCaseList *ListValue

	// Find out what the output type is: "higher level" types infect both,
	// so that binary operations use the same type on both sides.
	// e.g. binary operation of int and float causes the int to be cast to float.
	for _, val := range parametersIn {
		if val.GetValueType() > valType {
			valType = val.GetValueType()
		}
		if listVal, ok := val.(*ListValue); ok {
			specialCaseList = listVal
		}
	}

	// Special case: coercing to ints to lists.
	// We have to do it early when we have both parameters to hand, in order
	// to find out what the list is that we're working with.
	if valType == ValueTypeList {
		return coerceValuesToList(parametersIn, specialCaseList)
	}

	// Normal coercing (with standard casting)
	parametersOut := make([]Value, 0, len(parametersIn))
	for _, val := range parametersIn {
		casted, err := val.Cast(valType)
		if err != nil {
			return nil, &StoryException{Message: err.Error()}
		}
		if casted == nil {
			return nil, storyErrorf("Can't cast %v from %v to %v", val.GetValueObject(), val.GetValueType(), valType)
		}
		parametersOut = append(parametersOut, casted)
	}
	return parametersOut, nil
}

// coerceValuesToList turns the ints among the parameters into single item
// lists, using the list definition that the list parameter belongs to.
func coerceValuesToList(parametersIn []Value, list *ListValue) ([]Value, error) {
	parametersOut := make([]Value, 0, len(parametersIn))
	for _, val := range parametersIn {
		switch v := val.(type) {
		case *ListValue:
			parametersOut = append(parametersOut, v)
		case *IntValue:
			origin := list.Value.OriginOfMaxItem()
			if origin == nil {
				return nil, storyErrorf("Could not find List item with the value %d: the list has no origin", v.Value)
			}
			item, found := origin.ItemWithValue(v.Value)
			if !found {
				return nil, storyErrorf("Could not find List item with the value %d in %s", v.Value, origin.Name)
			}
			single := NewList()
			single.Add(item, v.Value)
			parametersOut = append(parametersOut, NewListValue(single))
		default:
			return nil, storyErrorf("Cannot mix Lists and %v values in this operation", val.GetValueType())
		}
	}
	return parametersOut, nil
}
