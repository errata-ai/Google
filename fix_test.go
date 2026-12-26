package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestFixes applies a rule's first suggestion in place of its match and
// checks the sentence that results.
func TestFixes(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct{ rule, in, want string }{
		{"Spacing", "Hello.  This is a test.", "Hello. This is a test."},
		{"Spacing", "Is it?   Yes.", "Is it? Yes."},
		{"Spacing", "One space.Here is more.", "One space. Here is more."},
		{"Exclamation", "Hello! Next sentence.", "Hello. Next sentence."},
		{"Exclamation", "That works!", "That works."},
		{"Contractions", "I hear it is fine.", "I hear it's fine."},
		{"GenderBias", "Two firemen met.", "Two firefighters met."},
		{"GenderBias", "Firemen met.", "Firefighters met."},
		{"Inclusive", "Ask the doorman.", "Ask the concierge."},
		{"OptionalPlurals", "Name the class(s) here.", "Name the class here."},
		{"OptionalPlurals", "Stop the process(s) now.", "Stop the process now."},
		{"OptionalPlurals", "Pick the item(s) you need.", "Pick the item you need."},
		{"OptionalSteps", "1. (Optional) Type a name.", "1. Optional: Type a name."},
		{"VersionRange", "Use Python 3.8 or higher.", "Use Python 3.8 or later."},
		{"VersionRange", "Version 2 and below fails.", "Version 2 and earlier fails."},
		{"Inclusive", "Two sanity checks help.", "Two quick checks help."},
		{"WordListCase", "The hard-coded names fail.", "The hardcoded names fail."},
		{"WordListCase", "Then untar the file.", "Then extract the file."},
		{"WordList", "Deploy to Cloud.", "Deploy to Google Cloud."},
	}

	for _, c := range cases {
		t.Run(c.rule+"/"+c.in, func(t *testing.T) {
			dir := t.TempDir()
			ini := "StylesPath = " + filepath.ToSlash(root) +
				"\nMinAlertLevel = suggestion\n\n[*.md]\nGoogle." + c.rule + " = YES\n"
			write(t, filepath.Join(dir, ".vale.ini"), ini)
			write(t, filepath.Join(dir, "test.md"), c.in+"\n")

			var files map[string][]json.RawMessage
			run(t, dir, &files, "--no-global", "--no-exit", "--output=JSON", "test.md")
			if len(files["test.md"]) != 1 {
				t.Fatalf("expected 1 alert, got %d", len(files["test.md"]))
			}
			raw := files["test.md"][0]

			var alert struct{ Match string }
			if err := json.Unmarshal(raw, &alert); err != nil {
				t.Fatal(err)
			}

			var fix struct {
				Suggestions []string `json:"suggestions"`
				Error       string   `json:"error"`
			}
			write(t, filepath.Join(dir, "alert.json"), string(raw))
			run(t, dir, &fix, "fix", "alert.json")
			if fix.Error != "" || len(fix.Suggestions) == 0 {
				t.Fatalf("no fix for %q: %s", alert.Match, fix.Error)
			}

			got := strings.Replace(c.in, alert.Match, fix.Suggestions[0], 1)
			if got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, dir string, v any, args ...string) {
	t.Helper()
	cmd := exec.Command("vale", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("vale %v: %v\n%s", args, err, out)
	}
	if err := json.Unmarshal(out, v); err != nil {
		t.Fatalf("vale %v: %v\n%s", args, err, out)
	}
}
