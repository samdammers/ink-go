package ink

import (
	"reflect"
	"testing"
)

func TestTrySplittingHeadTailWhitespace(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"no line breaks", "plain text", nil},
		{"only spaces around", "  text  ", nil},
		{"line break inside is left alone", "one\ntwo", nil},
		{"leading line break", "\ntext", []string{"\n", "text"}},
		{"trailing line break", "text\n", []string{"text", "\n"}},
		{"both ends", "\ntext\n", []string{"\n", "text", "\n"}},
		{
			"runs of line breaks collapse and outside spaces are kept",
			"  \n  \n     \n  the string \n is awesome \n     \n     ",
			[]string{"  ", "\n", "  the string \n is awesome ", "\n", "     "},
		},
		{"only a line break", "\n", []string{"\n"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, part := range trySplittingHeadTailWhitespace(NewStringValue(tt.in)) {
				got = append(got, part.Value)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCalculateNewlineOutputStateChange(t *testing.T) {
	tests := []struct {
		name string
		prev string
		curr string
		want outputStateChange
	}{
		{"nothing added", "Hello.\n", "Hello.\n", outputNoChange},
		{"only whitespace added", "Hello.\n", "Hello.\n  \t", outputNoChange},
		{"text added after the line break", "Hello.\n", "Hello.\nWorld", outputExtendedBeyondNewline},
		{"glue removed the line break", "Hello.\n", "Hello. World", outputNewlineRemoved},
		{"text shrank", "Hello.\n", "Hello.", outputNewlineRemoved},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := calculateNewlineOutputStateChange(tt.prev, tt.curr); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCleanOutputWhitespace(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"plain", "plain"},
		{"  leading and trailing  ", "leading and trailing"},
		{"runs   of \t spaces", "runs of spaces"},
		{"space before a line break \nnext", "space before a line break\nnext"},
		{"line one\n   line two", "line one\nline two"},
	}

	for _, tt := range tests {
		if got := cleanOutputWhitespace(tt.in); got != tt.want {
			t.Errorf("cleanOutputWhitespace(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
