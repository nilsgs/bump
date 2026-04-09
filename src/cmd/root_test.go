package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bump/internal/semver"
)

func TestResolvePart(t *testing.T) {
	part, err := resolvePart(false, false, false)
	if err != nil {
		t.Fatalf("resolvePart() unexpected error: %v", err)
	}
	if part != semver.PartPatch {
		t.Fatalf("resolvePart() = %v, want %v", part, semver.PartPatch)
	}

	part, err = resolvePart(false, true, false)
	if err != nil {
		t.Fatalf("resolvePart() unexpected error: %v", err)
	}
	if part != semver.PartMinor {
		t.Fatalf("resolvePart() = %v, want %v", part, semver.PartMinor)
	}

	_, err = resolvePart(false, true, true)
	if err == nil {
		t.Fatal("resolvePart() expected error for multiple flags")
	}
}

func TestRootCommandBumpsFromSubdirectory(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "VERSION"), []byte("1.2.3\n"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	subdir := filepath.Join(root, "src", "nested")
	if err := os.MkdirAll(subdir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	previous, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() error = %v", err)
	}
	defer func() {
		if chdirErr := os.Chdir(previous); chdirErr != nil {
			t.Fatalf("Chdir() restore error = %v", chdirErr)
		}
	}()

	if err := os.Chdir(subdir); err != nil {
		t.Fatalf("Chdir() error = %v", err)
	}

	cmd := NewRootCmd()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"--major"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	data, err := os.ReadFile(filepath.Join(root, "VERSION"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if got := string(data); got != "2.0.0\n" {
		t.Fatalf("VERSION = %q, want %q", got, "2.0.0\n")
	}
	if !strings.Contains(stdout.String(), "VERSION (version): 1.2.3 -> 2.0.0") {
		t.Fatalf("stdout = %q, missing updated version line", stdout.String())
	}
}
