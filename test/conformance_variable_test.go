package test

import "testing"

// TestVariableSpec is the translation of VariableSpecTest.java.
func TestVariableSpec(t *testing.T) {
	// "- be declared with a VAR statement and print out a text value when used in
	// content"
	runSpec(t, "variableDeclaration", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/variable/variable-declaration.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "\"My name is Jean Passepartout, but my friend's call me Jackie. I'm 23 years old.\"", textAt(t, text, 0))
	})

	// "- be declared with a VAR statement and print out a text value when used in
	// content"
	runSpec(t, "varCalc", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/variable/varcalc.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "The values are true and -1 and -6 and aa.", textAt(t, text, 0))
	})

	runSpec(t, "varStringIncBug", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/variable/varstringinc.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)

		chooseChoiceIndex(t, story, 0)
		// Java: System.out.println("-VAR A->" + story.getVariablesState().get("v").toString());
		// The toString() call throws on a null value, so a nil value aborts here too.
		if v := story.GetVariablesState().Get("v"); v == nil {
			t.Fatalf("variable \"v\" is nil")
		} else {
			t.Logf("-VAR A->%v", v)
		}
		text = text[:0]
		nextAll(t, story, &text)
		// Java: System.out.println("--VAR A->" + story.getVariablesState().get("v").toString());
		// The toString() call throws on a null value, so a nil value aborts here too.
		if v := story.GetVariablesState().Get("v"); v == nil {
			t.Fatalf("variable \"v\" is nil")
		} else {
			t.Logf("--VAR A->%v", v)
		}

		assertEquals(t, 2, len(text))
		assertEquals(t, "ab.", textAt(t, text, 1))
	})

	// "- be declarable as diverts and be usable in text"
	runSpec(t, "varDivert", func(t *testing.T) {
		var text []string

		json := readInkJSON(t, "testdata/variable/var-divert.ink.json")
		story := newStory(t, json)

		nextAll(t, story, &text)
		chooseChoiceIndex(t, story, 1)

		text = text[:0]
		nextAll(t, story, &text)
		assertEquals(t, 1, len(text))
		assertEquals(t, "Everybody dies.", textAt(t, text, 0))
	})
}
