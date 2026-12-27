package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDocumentedGoVersion(t *testing.T) {
	mod, err := os.ReadFile("../../go.mod")
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`(?m)^go\s+(\S+)`).FindSubmatch(mod)
	if match == nil {
		t.Fatal("missing go directive in go.mod")
	}

	want := "Go " + string(match[1]) + " or later"
	for _, file := range []string{"README.md", "CONTRIBUTING.md"} {
		doc, err := os.ReadFile("../../" + file)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(doc), want) {
			t.Errorf("%s: expected prerequisite %q from go.mod", file, want)
		}
	}
}
