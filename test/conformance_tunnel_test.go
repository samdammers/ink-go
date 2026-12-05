package test

import "testing"

// TestTunnelSpec is the translation of TunnelSpecTest.java.
func TestTunnelSpec(t *testing.T) {
	// "- Test for tunnel onwards divert override"
	runSpec(t, "testTunnelOnwardsDivertOverride", func(t *testing.T) {
		json := readInkJSON(t, "testdata/tunnels/tunnel-onwards-divert-override.ink.json")
		story := newStory(t, json)

		assertEquals(t, "This is A\nNow in B.\n", continueMaximally(t, story))
	})
}
