package test

import "testing"

// TestFunctionSpec is the translation of FunctionSpecTest.java.
func TestFunctionSpec(t *testing.T) {
	// "- return a value from a function in a variable expression"
	runSpec(t, "funcBasic", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/function/func-basic.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		assertEquals(t, 1, len(text))
		assertEquals(t, "The value of x is 4.4.", textAt(t, text, 0))
	})

	// "- return a value from a function with no parameters"
	runSpec(t, "funcNone", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/function/func-none.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The value of x is 3.8.", textAt(t, text, 0))
	})

	// "- handle conditionals in the function"
	runSpec(t, "funcInline", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/function/func-inline.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		assertEquals(t, 1, len(text))
		assertEquals(t, "The value of x is 4.4.", textAt(t, text, 0))
	})

	// "- be able to set a variable as a command"
	runSpec(t, "setVarFunc", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/function/setvar-func.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		assertEquals(t, 1, len(text))
		assertEquals(t, "The value is 6.", textAt(t, text, 0))
	})

	// "- handle conditionals and setting of variables (test 1)"
	runSpec(t, "complexFunc1", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/function/complex-func1.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		assertEquals(t, 1, len(text))
		assertEquals(t, "The values are 6 and 10.", textAt(t, text, 0))
	})

	// "- handle conditionals and setting of variables (test 2)"
	runSpec(t, "complexFunc2", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/function/complex-func2.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		assertEquals(t, 1, len(text))
		assertEquals(t, "The values are -1 and 0 and 1.", textAt(t, text, 0))
	})

	// "- handle conditionals and setting of variables (test 3)"
	runSpec(t, "complexFunc3", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/function/complex-func3.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		assertEquals(t, 1, len(text))
		assertEquals(t, "\"I will pay you 120 reales if you get the goods to their destination. The goods will take up 20 cargo spaces.\"", textAt(t, text, 0))
	})

	// "- random function"
	runSpec(t, "rnd", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/function/rnd-func.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		assertEquals(t, 4, len(text))
		assertEquals(t, "Rolling dice 1: 4.", textAt(t, text, 0))
		assertEquals(t, "Rolling dice 2: 1.", textAt(t, text, 1))
		assertEquals(t, "Rolling dice 3: 1.", textAt(t, text, 2))
		assertEquals(t, "Rolling dice 4: 5.", textAt(t, text, 3))
	})

	// "- TestEvaluatingFunctionVariableStateBug"
	runSpec(t, "evaluatingFunctionVariableStateBug", func(t *testing.T) {
		json := readInkJSON(t, "testdata/function/evaluating-function-variablestate-bug.ink.json")
		story := newStory(t, json)

		assertEquals(t, "Start\n", continueStory(t, story))
		assertEquals(t, "In tunnel.\n", continueStory(t, story))

		funcResult, err := story.EvaluateFunction("function_to_evaluate")
		if err != nil {
			t.Fatalf("EvaluateFunction: %v", err)
		}
		// Java: Assert.assertEquals("RIGHT", (String) funcResult)
		if funcResultString, ok := funcResult.(string); ok {
			assertEquals(t, "RIGHT", funcResultString)
		} else {
			t.Errorf("expected \"RIGHT\", got %T %#v", funcResult, funcResult)
		}

		assertEquals(t, "End\n", continueStory(t, story))
	})
}
