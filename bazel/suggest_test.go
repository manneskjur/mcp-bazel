package bazel

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSuggest(t *testing.T) {
	names := []string{"target", "project_path", "depth"}
	tests := []struct {
		in   string
		want []string
	}{
		{"targt", []string{"target"}},
		{"Target", []string{"target"}},
		{"projectpath", []string{"project_path"}},
		{"dep", []string{"depth"}},
		{"zzzzzz", nil},
		{"target", nil}, // exact match is not a typo
	}
	for _, tc := range tests {
		got := Suggest(tc.in, names)
		if !slices.Equal(got, tc.want) {
			t.Errorf("Suggest(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestCheckArguments(t *testing.T) {
	known := map[string]any{"target": nil, "project_path": nil}

	if err := CheckArguments(map[string]any{"target": "x"}, known); err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	err := CheckArguments(map[string]any{"targt": "x", "project_path": "."}, known)
	if err == nil {
		t.Fatal("expected error")
	}
	for _, want := range []string{`unknown argument "targt"`, `did you mean "target"?`, `"project_path", "target"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q missing %q", err, want)
		}
	}
}

func TestValidateProjectPath(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "my-workspace"), 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "file.txt")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := ValidateProjectPath(filepath.Join(root, "my-workspace")); err != nil {
		t.Errorf("existing dir: %v", err)
	}
	if err := ValidateProjectPath(file); err == nil || !strings.Contains(err.Error(), "not a directory") {
		t.Errorf("file: got %v", err)
	}

	err := ValidateProjectPath(filepath.Join(root, "my-workspce"))
	if err == nil || !strings.Contains(err.Error(), filepath.Join(root, "my-workspace")) {
		t.Errorf("typo: want suggestion, got %v", err)
	}

	// Missing intermediate directory: suggest a fix for the first bad component.
	err = ValidateProjectPath(filepath.Join(root, "my-workspce", "sub"))
	if err == nil || !strings.Contains(err.Error(), "nearest existing directory") ||
		!strings.Contains(err.Error(), filepath.Join(root, "my-workspace")) {
		t.Errorf("nested typo: got %v", err)
	}

	err = ValidateProjectPath(filepath.Join(root, "nothing-like-it"))
	if err == nil || strings.Contains(err.Error(), "did you mean") {
		t.Errorf("no match: got %v", err)
	}
}
