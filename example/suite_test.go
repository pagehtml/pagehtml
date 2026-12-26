package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// The test suite of the standard: every test for a reader. This is all that it
// takes to hold a program against the suite.
func TestSuite(t *testing.T) {
	files, _ := filepath.Glob("../tests/core/*/test.json")
	if len(files) == 0 {
		t.Fatal("the suite is not in ../tests")
	}
	for _, path := range files {
		var rule struct {
			Rule  string
			Tests []struct {
				Kind, File   string
				Right        any
				RightIsOneOf []any
			}
		}
		b, err := os.ReadFile(path)
		if err == nil {
			err = json.Unmarshal(b, &rule)
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range rule.Tests {
			if c.Kind != "read" {
				continue
			}
			t.Run(rule.Rule+"/"+c.File, func(t *testing.T) {
				b, err := readFile(filepath.Join(filepath.Dir(path), c.File))
				if err != nil {
					t.Fatal(err)
				}
				d, err := load(b, io.Discard)
				if err != nil {
					t.Fatal(err)
				}
				gave, _ := json.Marshal(read(d))
				var got any
				json.Unmarshal(gave, &got)
				right := c.RightIsOneOf
				if right == nil {
					right = []any{c.Right}
				}
				for _, r := range right {
					if holds(r, got) {
						return
					}
				}
				t.Errorf("gave %s", gave)
			})
		}
	}
}

// holds is how a result is compared: only what the test names counts, a list
// has to be as long, and false also stands for what is not there.
func holds(want, got any) bool {
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		for k, v := range w {
			ok = ok && (holds(v, g[k]) || v == false && g[k] == nil)
		}
		return ok
	case []any:
		g, ok := got.([]any)
		ok = ok && len(g) == len(w)
		for i := range w {
			ok = ok && holds(w[i], g[i])
		}
		return ok
	}
	return want == got
}
