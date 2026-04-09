package cmd

import (
	"bytes"
	"os"
	"os/exec"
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

func TestRootCommandCommitFlagCreatesCommit(t *testing.T) {
	ensureGitAvailable(t)

	root := initGitRepo(t)
	writeFile(t, filepath.Join(root, "VERSION"), "1.2.3\n")
	commitAll(t, root, "initial")

	previous, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() error = %v", err)
	}
	defer func() {
		if chdirErr := os.Chdir(previous); chdirErr != nil {
			t.Fatalf("Chdir() restore error = %v", chdirErr)
		}
	}()
	if err := os.Chdir(root); err != nil {
		t.Fatalf("Chdir() error = %v", err)
	}

	cmd := NewRootCmd()
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"--commit"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	data, err := os.ReadFile(filepath.Join(root, "VERSION"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if got := string(data); got != "1.2.4\n" {
		t.Fatalf("VERSION = %q, want %q", got, "1.2.4\n")
	}

	message := runGit(t, root, "log", "-1", "--pretty=%B")
	if !strings.Contains(message, "Bump version to 1.2.4") {
		t.Fatalf("commit message = %q, missing subject", message)
	}
	if !strings.Contains(message, "VERSION (version): 1.2.3 -> 1.2.4") {
		t.Fatalf("commit message = %q, missing body line", message)
	}
	if !strings.Contains(stdout.String(), "Created commit: Bump version to 1.2.4") {
		t.Fatalf("stdout = %q, missing commit summary", stdout.String())
	}
}

func TestRootCommandCommitFlagFailsOnDirtyWorktree(t *testing.T) {
	ensureGitAvailable(t)

	root := initGitRepo(t)
	writeFile(t, filepath.Join(root, "VERSION"), "1.2.3\n")
	commitAll(t, root, "initial")
	writeFile(t, filepath.Join(root, "notes.txt"), "untracked\n")

	previous, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() error = %v", err)
	}
	defer func() {
		if chdirErr := os.Chdir(previous); chdirErr != nil {
			t.Fatalf("Chdir() restore error = %v", chdirErr)
		}
	}()
	if err := os.Chdir(root); err != nil {
		t.Fatalf("Chdir() error = %v", err)
	}

	cmd := NewRootCmd()
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"-c"})

	err = cmd.Execute()
	if err == nil {
		t.Fatal("Execute() expected error")
	}
	if !strings.Contains(err.Error(), "working tree is not clean") {
		t.Fatalf("error = %q, want dirty worktree message", err)
	}

	data, readErr := os.ReadFile(filepath.Join(root, "VERSION"))
	if readErr != nil {
		t.Fatalf("ReadFile() error = %v", readErr)
	}
	if got := string(data); got != "1.2.3\n" {
		t.Fatalf("VERSION = %q, want %q", got, "1.2.3\n")
	}
}

func ensureGitAvailable(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not available")
	}
}

func initGitRepo(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	runGit(t, root, "init")
	runGit(t, root, "config", "user.email", "test@example.com")
	runGit(t, root, "config", "user.name", "Test User")
	return root
}

func commitAll(t *testing.T, root string, message string) {
	t.Helper()
	runGit(t, root, "add", ".")
	runGit(t, root, "commit", "-m", message)
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}

func runGit(t *testing.T, root string, args ...string) string {
	t.Helper()

	cmd := exec.Command("git", args...)
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, output)
	}
	return strings.TrimSpace(string(output))
}
