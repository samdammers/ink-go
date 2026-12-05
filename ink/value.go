package ink

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ValueType identifies the type of a Value object.
//
// The order is significant and matches the reference runtimes: when an
// operation is given parameters of different types, they are all coerced to
// the type that comes last in this list.
type ValueType int

const (
	// ValueTypeNoType is the type of something that isn't a value.
	ValueTypeNoType ValueType = iota - 1
	// ValueTypeBool is the type for boolean values.
	ValueTypeBool
	// ValueTypeInt is the type for integer values.
	ValueTypeInt
	// ValueTypeFloat is the type for float values.
	ValueTypeFloat
	// ValueTypeList is the type for list values.
	ValueTypeList
	// ValueTypeString is the type for string values.
	ValueTypeString
	// ValueTypeDivertTarget is the type for divert target values.
	ValueTypeDivertTarget
	// ValueTypeVariablePointer is the type for variable pointer values.
	ValueTypeVariablePointer
)

var valueTypeNames = [...]string{"Bool", "Int", "Float", "List", "String", "DivertTarget", "VariablePointer"}

// String returns the name of the value type, as used in error messages.
func (t ValueType) String() string {
	if t >= 0 && int(t) < len(valueTypeNames) {
		return valueTypeNames[t]
	}
	return "NoType"
}

// Value is the interface for all value types.
type Value interface {
	RuntimeObject
	GetValueType() ValueType
	IsTruthy() bool
	Cast(newType ValueType) (Value, error)
	GetValueObject() any
}

// value is the base struct for all value types.
// It is generic and embeds BaseRuntimeObject.
type value[T any] struct {
	BaseRuntimeObject
	Value T
}

// GetValueObject returns the underlying value as interface{}.
func (v *value[T]) GetValueObject() any {
	return v.Value
}

// badCast is the error for a cast between types that can't be converted.
func badCast(v Value, targetType ValueType) error {
	return fmt.Errorf("can't cast %v from %v to %v", v.GetValueObject(), v.GetValueType(), targetType)
}

// wrapInt32 wraps an integer to the 32 bit range that ink integers have in
// the reference runtimes.
func wrapInt32(v int) int {
	return int(int32(v)) //nolint:gosec // deliberate 32 bit wrap-around
}

// floatToInt truncates towards zero and saturates at the 32 bit limits.
func floatToInt(f float64) int {
	switch {
	case math.IsNaN(f):
		return 0
	case f >= math.MaxInt32:
		return math.MaxInt32
	case f <= math.MinInt32:
		return math.MinInt32
	}
	return int(f)
}

// widenFloat32 converts the result of 32 bit arithmetic to a float64 that has
// the same shortest decimal form, e.g. float32(4.4) becomes 4.4 rather than
// 4.400000095367432.
func widenFloat32(f float32) float64 {
	f64 := float64(f)
	if math.IsNaN(f64) || math.IsInf(f64, 0) {
		return f64
	}
	widened, err := strconv.ParseFloat(strconv.FormatFloat(f64, 'g', -1, 32), 64)
	if err != nil {
		return f64
	}
	return widened
}

// formatFloat prints a float the way the reference Java runtime does: as a
// 32 bit value in its shortest decimal form, always with a decimal point
// ("7.0"), switching to scientific notation outside of [1e-3, 1e7).
func formatFloat(f float64) string {
	f32 := float64(float32(f))
	switch {
	case math.IsNaN(f32):
		return "NaN"
	case math.IsInf(f32, 1):
		return "Infinity"
	case math.IsInf(f32, -1):
		return "-Infinity"
	case f32 == 0:
		if math.Signbit(f32) {
			return "-0.0"
		}
		return "0.0"
	}

	if abs := math.Abs(f32); abs >= 1e-3 && abs < 1e7 {
		s := strconv.FormatFloat(f32, 'f', -1, 32)
		if !strings.Contains(s, ".") {
			s += ".0"
		}
		return s
	}

	mantissa, exponent, _ := strings.Cut(strconv.FormatFloat(f32, 'e', -1, 32), "e")
	if !strings.Contains(mantissa, ".") {
		mantissa += ".0"
	}
	exp, _ := strconv.Atoi(exponent)
	return mantissa + "E" + strconv.Itoa(exp)
}

// --- StringValue ---

// StringValue is a value that holds a string.
type StringValue struct {
	value[string]
	isNewline          bool
	isInlineWhitespace bool
}

// NewStringValue creates a new StringValue.
func NewStringValue(val string) *StringValue {
	sv := &StringValue{}
	sv.Value = val
	sv.isNewline = (sv.Value == "\n")
	sv.isInlineWhitespace = strings.Trim(val, " \t") == ""
	return sv
}

// GetValueType returns the type of the value.
func (sv *StringValue) GetValueType() ValueType {
	return ValueTypeString
}

// IsTruthy returns true if the string is not empty.
func (sv *StringValue) IsTruthy() bool {
	return sv.Value != ""
}

// GetIsNewline returns true if the string is a newline.
func (sv *StringValue) GetIsNewline() bool {
	return sv.isNewline
}

// IsNonWhitespace returns true if the string has visible content, i.e. it is
// neither a line break nor only spaces and tabs.
func (sv *StringValue) IsNonWhitespace() bool {
	return !sv.isNewline && !sv.isInlineWhitespace
}

// String returns the string itself.
func (sv *StringValue) String() string {
	return sv.Value
}

// Cast converts the value to a new type. A string that can't be parsed as
// the requested number type casts to a nil Value with no error.
func (sv *StringValue) Cast(newType ValueType) (Value, error) {
	switch newType {
	case ValueTypeString:
		return sv, nil
	case ValueTypeInt:
		if i, err := strconv.ParseInt(sv.Value, 10, 32); err == nil {
			return NewIntValue(int(i)), nil
		}
		return nil, nil //nolint:nilnil // an unparseable number is "no value", as in the reference runtimes
	case ValueTypeFloat:
		if f, err := strconv.ParseFloat(strings.TrimSpace(sv.Value), 32); err == nil {
			return NewFloatValue(widenFloat32(float32(f))), nil
		}
		return nil, nil //nolint:nilnil // an unparseable number is "no value", as in the reference runtimes
	}
	return nil, badCast(sv, newType)
}

// --- IntValue ---

// IntValue is a value that holds an integer.
type IntValue struct {
	value[int]
}

// NewIntValue creates a new IntValue.
func NewIntValue(val int) *IntValue {
	iv := &IntValue{}
	iv.Value = val
	return iv
}

// GetValueType returns the type of the value.
func (iv *IntValue) GetValueType() ValueType {
	return ValueTypeInt
}

// IsTruthy returns true if the integer is not zero.
func (iv *IntValue) IsTruthy() bool {
	return iv.Value != 0
}

// String returns the decimal form of the integer.
func (iv *IntValue) String() string {
	return strconv.Itoa(iv.Value)
}

// Cast converts the value to a new type.
func (iv *IntValue) Cast(newType ValueType) (Value, error) {
	switch newType {
	case ValueTypeInt:
		return iv, nil
	case ValueTypeBool:
		return NewBoolValue(iv.Value != 0), nil
	case ValueTypeFloat:
		return NewFloatValue(float64(iv.Value)), nil
	case ValueTypeString:
		return NewStringValue(iv.String()), nil
	}
	return nil, badCast(iv, newType)
}

// --- FloatValue ---

// FloatValue is a value that holds a float.
//
// The value is stored as a float64, but ink floats are 32 bit: arithmetic and
// printing are done at 32 bit precision so that output matches the reference
// runtimes. See docs/decisions/0001-number-type-fidelity.md.
type FloatValue struct {
	value[float64]
}

// NewFloatValue creates a new FloatValue.
func NewFloatValue(val float64) *FloatValue {
	fv := &FloatValue{}
	fv.Value = val
	return fv
}

// GetValueType returns the type of the value.
func (fv *FloatValue) GetValueType() ValueType {
	return ValueTypeFloat
}

// IsTruthy returns true if the float is not zero.
func (fv *FloatValue) IsTruthy() bool {
	return fv.Value != 0.0
}

// String returns the float as the story prints it. A float always prints
// with a decimal point, e.g. "7.0".
func (fv *FloatValue) String() string {
	return formatFloat(fv.Value)
}

// Cast converts the value to a new type.
func (fv *FloatValue) Cast(newType ValueType) (Value, error) {
	switch newType {
	case ValueTypeFloat:
		return fv, nil
	case ValueTypeBool:
		return NewBoolValue(fv.Value != 0), nil
	case ValueTypeInt:
		return NewIntValue(floatToInt(fv.Value)), nil
	case ValueTypeString:
		return NewStringValue(fv.String()), nil
	}
	return nil, badCast(fv, newType)
}

// CreateValue creates a new Value from a Go value. It returns nil for nil
// and for types that ink can't represent.
func CreateValue(val any) Value {
	switch v := val.(type) {
	case bool:
		return NewBoolValue(v)
	case int:
		return NewIntValue(v)
	case int32:
		return NewIntValue(int(v))
	case int64:
		return NewIntValue(int(v))
	case float32:
		return NewFloatValue(widenFloat32(v))
	case float64:
		return NewFloatValue(v)
	case string:
		return NewStringValue(v)
	case *Path:
		return NewDivertTargetValue(v)
	case *List:
		return NewListValue(v)
	}
	return nil
}
