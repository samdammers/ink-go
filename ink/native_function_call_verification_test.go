package ink

import (
	"testing"
)

func TestNativeFunctionMathVerification(t *testing.T) {
	tests := []struct {
		name     string
		funcName string
		args     []RuntimeObject
		want     interface{} // int or float64 or string error substring
		wantErr  bool
	}{
		// Add
		{"Add Ints", "+", []RuntimeObject{NewIntValue(5), NewIntValue(3)}, 8, false},
		{"Add Floats", "+", []RuntimeObject{NewFloatValue(5.5), NewFloatValue(2.5)}, 8.0, false},
		{"Add Mixed", "+", []RuntimeObject{NewIntValue(5), NewFloatValue(2.5)}, 7.5, false},

		// Subtract
		{"Sub Ints", "-", []RuntimeObject{NewIntValue(10), NewIntValue(3)}, 7, false},
		{"Sub Floats", "-", []RuntimeObject{NewFloatValue(10.5), NewFloatValue(2.5)}, 8.0, false},
		{"Sub Mixed", "-", []RuntimeObject{NewIntValue(10), NewFloatValue(2.5)}, 7.5, false},

		// Multiply
		{"Mul Ints", "*", []RuntimeObject{NewIntValue(4), NewIntValue(3)}, 12, false},
		{"Mul Floats", "*", []RuntimeObject{NewFloatValue(2.5), NewFloatValue(4.0)}, 10.0, false},
		{"Mul Mixed", "*", []RuntimeObject{NewIntValue(4), NewFloatValue(1.5)}, 6.0, false},

		// Divide
		{"Div Ints Exact", "/", []RuntimeObject{NewIntValue(10), NewIntValue(2)}, 5, false},
		{"Div Ints trunc", "/", []RuntimeObject{NewIntValue(10), NewIntValue(3)}, 3, false},
		{"Div Floats", "/", []RuntimeObject{NewFloatValue(10.0), NewFloatValue(2.0)}, 5.0, false},
		{"Div Mixed", "/", []RuntimeObject{NewIntValue(10), NewFloatValue(2.0)}, 5.0, false},
		{"Div Zero", "/", []RuntimeObject{NewIntValue(10), NewIntValue(0)}, "division by zero", true},

		// Mod
		{"Mod Ints", "%", []RuntimeObject{NewIntValue(10), NewIntValue(3)}, 1, false},
		{"Mod Zero", "%", []RuntimeObject{NewIntValue(10), NewIntValue(0)}, "modulo by zero", true},

		// Equality
		{"Eq Ints", "==", []RuntimeObject{NewIntValue(5), NewIntValue(5)}, true, false},
		{"Neq Ints", "==", []RuntimeObject{NewIntValue(5), NewIntValue(6)}, false, false},
		{"Eq Mixed", "==", []RuntimeObject{NewIntValue(5), NewFloatValue(5.0)}, true, false},
		{"Neq Mixed", "!=", []RuntimeObject{NewIntValue(5), NewFloatValue(5.0)}, false, false},

		// Comparison
		{"Greater Ints", ">", []RuntimeObject{NewIntValue(6), NewIntValue(5)}, true, false},
		{"Greater Mixed", ">", []RuntimeObject{NewFloatValue(5.5), NewIntValue(5)}, true, false},
		{"Less Mixed", "<", []RuntimeObject{NewIntValue(5), NewFloatValue(5.5)}, true, false},
		{"GreaterEq Ints", ">=", []RuntimeObject{NewIntValue(5), NewIntValue(5)}, true, false},
		{"LessEq Floats", "<=", []RuntimeObject{NewFloatValue(5.5), NewFloatValue(5.0)}, false, false},

		// Logic
		{"And", "&&", []RuntimeObject{NewIntValue(1), NewIntValue(0)}, false, false},
		{"Or", "||", []RuntimeObject{NewIntValue(1), NewIntValue(0)}, true, false},
		{"Not", "!", []RuntimeObject{NewIntValue(0)}, true, false},
		{"And Bools", "&&", []RuntimeObject{NewBoolValue(true), NewBoolValue(true)}, true, false},

		// Unary and functions
		{"Negate Int", "_", []RuntimeObject{NewIntValue(5)}, -5, false},
		{"Negate Float", "_", []RuntimeObject{NewFloatValue(2.5)}, -2.5, false},
		{"Min", "MIN", []RuntimeObject{NewIntValue(3), NewIntValue(7)}, 3, false},
		{"Max Mixed", "MAX", []RuntimeObject{NewIntValue(3), NewFloatValue(7.5)}, 7.5, false},
		{"Pow Ints gives float", "POW", []RuntimeObject{NewIntValue(2), NewIntValue(3)}, 8.0, false},
		{"Floor", "FLOOR", []RuntimeObject{NewFloatValue(2.5)}, 2.0, false},
		{"Ceiling", "CEILING", []RuntimeObject{NewFloatValue(2.5)}, 3.0, false},
		{"Int", "INT", []RuntimeObject{NewFloatValue(2.9)}, 2, false},
		{"Float", "FLOAT", []RuntimeObject{NewIntValue(2)}, 2.0, false},

		// 32 bit numbers, as in the reference runtimes
		{"Float arithmetic is 32 bit", "+", []RuntimeObject{NewFloatValue(2.4), NewIntValue(2)}, 4.4, false},
		{"Int overflow wraps", "+", []RuntimeObject{NewIntValue(2147483647), NewIntValue(1)}, -2147483648, false},

		// Strings
		{"Concat", "+", []RuntimeObject{NewStringValue("a"), NewStringValue("b")}, "ab", false},
		{"Concat Mixed", "+", []RuntimeObject{NewStringValue("n: "), NewIntValue(1)}, "n: 1", false},
		{"Concat Float", "+", []RuntimeObject{NewStringValue("n: "), NewFloatValue(7)}, "n: 7.0", false},
		{"Eq Strings", "==", []RuntimeObject{NewStringValue("a"), NewStringValue("a")}, true, false},
		{"Has String", "?", []RuntimeObject{NewStringValue("hello"), NewStringValue("ell")}, true, false},
		{"Hasnt String", "!?", []RuntimeObject{NewStringValue("hello"), NewStringValue("ell")}, false, false},

		// Errors
		{"Void operand", "+", []RuntimeObject{NewIntValue(1), NewVoid()}, "void value", true},
		{"Unsupported for type", "-", []RuntimeObject{NewStringValue("a"), NewStringValue("b")}, "Cannot perform", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nf := NewNativeFunctionCall(tt.funcName)
			got, err := nf.Call(tt.args)

			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error containing %q, got nil", tt.want)
				}
				// check error string if needed
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			switch v := got.(type) {
			case *IntValue:
				if wantInt, ok := tt.want.(int); ok {
					if v.Value != wantInt {
						t.Errorf("got %d, want %d", v.Value, wantInt)
					}
				} else {
					t.Errorf("got IntValue, want %T", tt.want)
				}
			case *FloatValue:
				if wantFloat, ok := tt.want.(float64); ok {
					if v.Value != wantFloat {
						t.Errorf("got %f, want %f", v.Value, wantFloat)
					}
				} else {
					t.Errorf("got FloatValue, want %T", tt.want)
				}
			case *BoolValue:
				if v.Value != tt.want {
					t.Errorf("got %v, want %v", v.Value, tt.want)
				}
			case *StringValue:
				if v.Value != tt.want {
					t.Errorf("got %q, want %q", v.Value, tt.want)
				}
			default:
				t.Errorf("unexpected return type: %T", got)
			}
		})
	}
}
