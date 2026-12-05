//nolint:misspell // comments and messages are carried over verbatim from the Java suite ("existant", "savour")
package test

import "testing"

// TestRuntimeSpec is the translation of RuntimeSpecTest.java.
//
// The Java external function tests bind ExternalFunction, ExternalFunction0,
// ExternalFunction1, ExternalFunction2 and ExternalFunction3 instances. Go has
// the single ink.ExternalFunction signature, so each closure spells out what
// the Java base class did: the arity check (expectArgs), then either the
// default unchecked cast of each argument (castInt, castFloat) or the
// overridden coerceArg, which calls story.tryCoerce (tryCoerce here).
func TestRuntimeSpec(t *testing.T) {
	// Test external function call.
	runSpec(t, "externalFunction", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/runtime/external-function-2-arg.ink.json")
		story := newStory(t, json)

		// Java: new ExternalFunction<Integer>() with
		// x = story.tryCoerce(args[0], Integer.class),
		// y = story.tryCoerce(args[1], Integer.class), return x - y.
		err := story.BindExternalFunction("externalFunction", func(args []any) (any, error) {
			x, err := tryCoerce[int](args[0])
			if err != nil {
				return nil, err
			}
			y, err := tryCoerce[int](args[1])
			if err != nil {
				return nil, err
			}
			return x - y, nil
		})
		if err != nil {
			t.Fatalf("BindExternalFunction: %v", err)
		}

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The value is -1.", textAt(t, text, 0))
	})

	// Test external function zero arguments call.
	runSpec(t, "externalFunctionZeroArguments", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/runtime/external-function-0-arg.ink.json")
		story := newStory(t, json)

		// Java: new ExternalFunction0<String>(), return "Hello world".
		err := story.BindExternalFunction("externalFunction", func(args []any) (any, error) {
			if err := expectArgs(args, 0); err != nil {
				return nil, err
			}
			return "Hello world", nil
		})
		if err != nil {
			t.Fatalf("BindExternalFunction: %v", err)
		}

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The value is Hello world.", textAt(t, text, 0))
	})

	// Test external function one argument call.
	runSpec(t, "externalFunctionOneArgument", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/runtime/external-function-1-arg.ink.json")
		story := newStory(t, json)

		// Java: new ExternalFunction1<Integer, Boolean>(), return arg != 1.
		err := story.BindExternalFunction("externalFunction", func(args []any) (any, error) {
			if err := expectArgs(args, 1); err != nil {
				return nil, err
			}
			arg, err := castInt(args[0])
			if err != nil {
				return nil, err
			}
			return arg != 1, nil
		})
		if err != nil {
			t.Fatalf("BindExternalFunction: %v", err)
		}

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The value is false.", textAt(t, text, 0))
	})

	// Test external function one argument call. Overrides coerce method.
	runSpec(t, "externalFunctionOneArgumentCoerceOverride", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/runtime/external-function-1-arg.ink.json")
		story := newStory(t, json)

		// Java: new ExternalFunction1<Boolean, Boolean>() with
		// coerceArg = story.tryCoerce(arg, Boolean.class), return !arg.
		err := story.BindExternalFunction("externalFunction", func(args []any) (any, error) {
			if err := expectArgs(args, 1); err != nil {
				return nil, err
			}
			arg, err := tryCoerce[bool](args[0])
			if err != nil {
				return nil, err
			}
			return !arg, nil
		})
		if err != nil {
			t.Fatalf("BindExternalFunction: %v", err)
		}

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The value is false.", textAt(t, text, 0))
	})

	// Test external function two arguments call.
	runSpec(t, "externalFunctionTwoArguments", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/runtime/external-function-2-arg.ink.json")
		story := newStory(t, json)

		// Java: new ExternalFunction2<Integer, Float, Integer>(),
		// return (int) (x - y).
		err := story.BindExternalFunction("externalFunction", func(args []any) (any, error) {
			if err := expectArgs(args, 2); err != nil {
				return nil, err
			}
			x, err := castInt(args[0])
			if err != nil {
				return nil, err
			}
			y, err := castFloat(args[1])
			if err != nil {
				return nil, err
			}
			return int(float64(x) - y), nil
		})
		if err != nil {
			t.Fatalf("BindExternalFunction: %v", err)
		}

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The value is -1.", textAt(t, text, 0))
	})

	// Test external function two arguments call. Overrides coerce methods.
	runSpec(t, "externalFunctionTwoArgumentsCoerceOverride", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/runtime/external-function-2-arg.ink.json")
		story := newStory(t, json)

		// Java: new ExternalFunction2<Integer, Integer, Integer>() with
		// coerceArg0 and coerceArg1 = story.tryCoerce(arg, Integer.class),
		// return x - y.
		err := story.BindExternalFunction("externalFunction", func(args []any) (any, error) {
			if err := expectArgs(args, 2); err != nil {
				return nil, err
			}
			x, err := tryCoerce[int](args[0])
			if err != nil {
				return nil, err
			}
			y, err := tryCoerce[int](args[1])
			if err != nil {
				return nil, err
			}
			return x - y, nil
		})
		if err != nil {
			t.Fatalf("BindExternalFunction: %v", err)
		}

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The value is -1.", textAt(t, text, 0))
	})

	// Test external function three arguments call.
	runSpec(t, "externalFunctionThreeArguments", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/runtime/external-function-3-arg.ink.json")
		story := newStory(t, json)

		// Java: new ExternalFunction3<Integer, Integer, Integer, Integer>(),
		// return x + y + z.
		err := story.BindExternalFunction("externalFunction", func(args []any) (any, error) {
			if err := expectArgs(args, 3); err != nil {
				return nil, err
			}
			x, err := castInt(args[0])
			if err != nil {
				return nil, err
			}
			y, err := castInt(args[1])
			if err != nil {
				return nil, err
			}
			z, err := castInt(args[2])
			if err != nil {
				return nil, err
			}
			return x + y + z, nil
		})
		if err != nil {
			t.Fatalf("BindExternalFunction: %v", err)
		}

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The value is 6.", textAt(t, text, 0))
	})

	// Test external function three arguments call. Overrides coerce methods.
	runSpec(t, "externalFunctionThreeArgumentsCoerceOverride", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/runtime/external-function-3-arg.ink.json")
		story := newStory(t, json)

		// Java: new ExternalFunction3<Integer, Integer, Integer, Integer>() with
		// coerceArg0, coerceArg1 and coerceArg2 =
		// story.tryCoerce(arg, Integer.class), return x + y + z.
		err := story.BindExternalFunction("externalFunction", func(args []any) (any, error) {
			if err := expectArgs(args, 3); err != nil {
				return nil, err
			}
			x, err := tryCoerce[int](args[0])
			if err != nil {
				return nil, err
			}
			y, err := tryCoerce[int](args[1])
			if err != nil {
				return nil, err
			}
			z, err := tryCoerce[int](args[2])
			if err != nil {
				return nil, err
			}
			return x + y + z, nil
		})
		if err != nil {
			t.Fatalf("BindExternalFunction: %v", err)
		}

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The value is 6.", textAt(t, text, 0))
	})

	// Test external function fallback.
	runSpec(t, "externalFunctionFallback", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/runtime/external-function-2-arg.ink.json")
		story := newStory(t, json)

		story.SetAllowExternalFunctionFallbacks(true)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The value is 7.0.", textAt(t, text, 0))
	})

	// Test variable observers.
	runSpec(t, "variableObservers", func(t *testing.T) {
		var text []string

		// Java: private static int variableObserversExpectedValue = 5;
		variableObserversExpectedValue := 5

		json := readInkJSON(t, "testdata/runtime/variable-observers.ink.json")
		story := newStory(t, json)

		err := story.ObserveVariable("x", func(variableName string, newValue any) {
			// Each Assert.fail() in the Java observer throws, so nothing after
			// it runs; hence the returns.
			if variableName != "x" {
				t.Errorf("observer called for variable %q, expected \"x\"", variableName)
				return
			}

			// Java: if ((int) newValue != variableObserversExpectedValue) Assert.fail();
			value, ok := newValue.(int)
			if !ok {
				t.Errorf("observer received %T %#v, expected an int", newValue, newValue)
				return
			}
			if value != variableObserversExpectedValue {
				t.Errorf("observer received %d, expected %d", value, variableObserversExpectedValue)
				return
			}

			variableObserversExpectedValue = 10
		})
		if err != nil {
			t.Fatalf("ObserveVariable: %v", err)
		}

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 0)
		nextAll(t, story, &text)

		assertEquals(t, 10, variableObserversExpectedValue)
	})

	// Test set/get variables from code.
	runSpec(t, "setAndGetVariable", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/runtime/set-get-variables.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		assertEquals(t, 10, intValue(t, story.GetVariablesState().Get("x")))

		setVariable(t, story, "x", 15)

		assertEquals(t, 15, intValue(t, story.GetVariablesState().Get("x")))

		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, "OK", textAt(t, text, 0))
	})

	// Test non existant variable.
	runSpec(t, "testSetNonExistantVariable", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/runtime/set-get-variables.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		// Java: set("y", "earth") must throw a StoryException, otherwise
		// Assert.fail("Setting non existant variable.").
		if err := story.GetVariablesState().Set("y", "earth"); err == nil {
			t.Errorf("Setting non existant variable.")
		}

		assertEquals(t, 10, intValue(t, story.GetVariablesState().Get("x")))

		setVariable(t, story, "x", 15)

		assertEquals(t, 15, intValue(t, story.GetVariablesState().Get("x")))

		chooseChoiceIndex(t, story, 0)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, "OK", textAt(t, text, 0))
	})

	// Jump to knot from code.
	runSpec(t, "jumpKnot", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/runtime/jump-knot.ink.json")
		story := newStory(t, json)

		choosePathString(t, story, "two")
		nextAll(t, story, &text)
		assertEquals(t, "Two", textAt(t, text, 0))

		text = text[:0]
		choosePathString(t, story, "three")
		nextAll(t, story, &text)
		assertEquals(t, "Three", textAt(t, text, 0))

		text = text[:0]
		choosePathString(t, story, "one")
		nextAll(t, story, &text)
		assertEquals(t, "One", textAt(t, text, 0))

		text = text[:0]
		choosePathString(t, story, "two")
		nextAll(t, story, &text)
		assertEquals(t, "Two", textAt(t, text, 0))
	})

	// Test the Profiler.
	runSpec(t, "profiler", func(t *testing.T) {
		t.Skip("profiler is not ported")

		// The Java test has no assertions. It loads runtime/jump-knot.ink, calls
		// story.startProfiling(), jumps to "two", "three", "one" and "two"
		// (nextAll after each), then prints profiler.report() and calls
		// story.endProfiling().
	})

	// Jump to stitch from code.
	runSpec(t, "jumpStitch", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/runtime/jump-stitch.ink.json")
		story := newStory(t, json)

		choosePathString(t, story, "two.sthree")
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "Two.3", textAt(t, text, 0))

		text = text[:0]
		choosePathString(t, story, "one.stwo")
		nextAll(t, story, &text)
		assertEquals(t, "One.2", textAt(t, text, 0))

		text = text[:0]
		choosePathString(t, story, "one.sone")
		nextAll(t, story, &text)
		assertEquals(t, "One.1", textAt(t, text, 0))

		text = text[:0]
		choosePathString(t, story, "two.stwo")
		nextAll(t, story, &text)
		assertEquals(t, "Two.2", textAt(t, text, 0))
	})

	// Read the visit counts from code. The .ink file must be compiled with the '-c'
	// flag in inklecate.
	runSpec(t, "readVisitCounts", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/runtime/read-visit-counts.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 4, visitCountAtPathString(t, story, "two.s2"))
		assertEquals(t, 5, visitCountAtPathString(t, story, "two"))
	})

	runSpec(t, "testLoadSave", func(t *testing.T) {
		json := readInkJSON(t, "testdata/runtime/load-save.ink.json")
		story := newStory(t, json)

		var text []string

		nextAll(t, story, &text)

		assertEquals(t, 1, len(text))
		assertEquals(t, "We arrived into London at 9.45pm exactly.", textAt(t, text, 0))

		// String choicesText = getChoicesText(story);
		// assertThat(choicesText, is(
		// "0:\"There is not a moment to lose!\"\n1:\"Monsieur, let us savour this moment!\"\n2:We hurried home\n"));

		// save the game state
		saveString := stateToJSON(t, story)

		// recreate game and load state
		story = newStory(t, json)
		stateLoadJSON(t, story, saveString)

		chooseChoiceIndex(t, story, 0)

		nextAll(t, story, &text)
		assertEquals(t, "\"There is not a moment to lose!\" I declared.", textAt(t, text, 1))
		assertEquals(t, "We hurried home to Savile Row as fast as we could.", textAt(t, text, 2))

		// check that we are at the end
		assertEquals(t, false, story.CanContinue())
		assertEquals(t, 0, len(story.GetCurrentChoices()))
	})
}
