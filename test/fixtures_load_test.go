package test

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// TestAllFixturesLoad checks that every compiled story in testdata can be
// loaded, i.e. that the loader knows every token the ink compiler emits for
// them. Whether each story then runs correctly is the job of the conformance
// specs.
func TestAllFixturesLoad(t *testing.T) {
	count := 0

	err := filepath.WalkDir("testdata", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".ink.json") {
			return nil
		}

		count++
		t.Run(filepath.ToSlash(strings.TrimPrefix(path, "testdata"+string(filepath.Separator))), func(t *testing.T) {
			newStory(t, readInkJSON(t, path))
		})

		return nil
	})
	if err != nil {
		t.Fatalf("walking testdata: %v", err)
	}

	if count == 0 {
		t.Fatal("no .ink.json fixtures found in testdata")
	}
}
