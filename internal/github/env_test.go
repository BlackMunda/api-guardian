package github

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func envOf(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func fileOf(content string) func(string) ([]byte, error) {
	return func(string) ([]byte, error) { return []byte(content), nil }
}

func TestParseRepo(t *testing.T) {
	if o, n, err := ParseRepo("octo/demo"); err != nil || o != "octo" || n != "demo" {
		t.Errorf("got %q %q %v", o, n, err)
	}
	for _, bad := range []string{"", "octo", "a/b/c", "/x", "x/"} {
		if _, _, err := ParseRepo(bad); err == nil {
			t.Errorf("ParseRepo(%q) should fail", bad)
		}
	}
}

func TestTargetFromEnv(t *testing.T) {
	env := envOf(map[string]string{"GITHUB_REPOSITORY": "octo/demo", "GITHUB_EVENT_PATH": "/event.json"})

	got, err := TargetFromEnv(env, fileOf(`{"pull_request": {"number": 42}, "action": "opened"}`))
	if err != nil || got != (Target{"octo", "demo", 42}) {
		t.Errorf("pull_request event: got %+v, %v", got, err)
	}

	// Some events put the number at the top level.
	got, err = TargetFromEnv(env, fileOf(`{"number": 9}`))
	if err != nil || got.PR != 9 {
		t.Errorf("top-level number: got %+v, %v", got, err)
	}
}

func TestTargetFromEnvErrorsKeepPartialResult(t *testing.T) {
	env := envOf(map[string]string{"GITHUB_REPOSITORY": "octo/demo", "GITHUB_EVENT_PATH": "/event.json"})

	got, err := TargetFromEnv(env, fileOf(`{"ref": "refs/heads/main"}`)) // e.g. a push event
	if err == nil {
		t.Error("an event without a PR number should be an error")
	}
	if got.Owner != "octo" || got.Repo != "demo" {
		t.Errorf("repo should still be returned so flags can fill in the PR: %+v", got)
	}

	if _, err := TargetFromEnv(envOf(nil), fileOf("{}")); err == nil {
		t.Error("missing GITHUB_EVENT_PATH should be an error")
	}
	if _, err := TargetFromEnv(env, func(string) ([]byte, error) { return nil, errors.New("boom") }); err == nil {
		t.Error("unreadable event file should be an error")
	}
	if _, err := TargetFromEnv(env, fileOf("not json")); err == nil {
		t.Error("invalid JSON should be an error")
	}
}

func TestWriteStepSummary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "summary.md")
	env := envOf(map[string]string{"GITHUB_STEP_SUMMARY": path})

	if err := WriteStepSummary(env, "one"); err != nil {
		t.Fatal(err)
	}
	if err := WriteStepSummary(env, "two"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != "one\ntwo\n" {
		t.Errorf("summary should be appended to, got %q", data)
	}
}

func TestWriteStepSummaryOutsideActionsIsNoop(t *testing.T) {
	if err := WriteStepSummary(envOf(nil), "x"); err != nil {
		t.Errorf("should be a no-op, got %v", err)
	}
}
