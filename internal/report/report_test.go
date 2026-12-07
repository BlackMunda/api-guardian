package report

import (
	"bytes"
	"strings"
	"testing"

	"guardian/internal/diff"
)

func TestTextListsBreakingFirstAndSummarizes(t *testing.T) {
	changes := []diff.Change{
		{Method: "GET", Path: "/safe", Message: "new thing", Severity: diff.Safe},
		{Method: "GET", Path: "/broken", Message: "gone", Severity: diff.Breaking},
	}
	var buf bytes.Buffer
	Text(&buf, changes)
	out := buf.String()

	if strings.Index(out, "/broken") > strings.Index(out, "/safe") {
		t.Error("breaking changes should be printed before safe ones")
	}
	if !strings.Contains(out, "Result: 1 breaking, 1 safe  (exit code 1)") {
		t.Errorf("missing or wrong summary line:\n%s", out)
	}
}

func TestTextNoChanges(t *testing.T) {
	var buf bytes.Buffer
	Text(&buf, nil)
	if !strings.Contains(buf.String(), "No API changes detected.") {
		t.Errorf("got %q", buf.String())
	}
}

func TestJSONEmptyIsArrayNotNull(t *testing.T) {
	var buf bytes.Buffer
	if err := JSON(&buf, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"changes": []`) {
		t.Errorf("empty result should be an empty array, got:\n%s", buf.String())
	}
}
