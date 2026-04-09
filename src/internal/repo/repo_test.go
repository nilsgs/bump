package repo

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestFindRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".git"), []byte("gitdir: .git/worktrees/test\n"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	subdir := filepath.Join(root, "src", "nested")
	if err := os.MkdirAll(subdir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	got, err := FindRoot(subdir)
	if err != nil {
		t.Fatalf("FindRoot() unexpected error: %v", err)
	}
	if got != root {
		t.Fatalf("FindRoot() = %q, want %q", got, root)
	}
}

func TestDiscoverVersionFiles(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "src", "nested"), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "node_modules", "pkg"), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	files := []string{
		filepath.Join(root, "VERSION"),
		filepath.Join(root, ".curriculum"),
		filepath.Join(root, "src", "nested", "package.json"),
		filepath.Join(root, "src", "nested", "App.csproj"),
		filepath.Join(root, "src", "nested", "Directory.Build.props"),
		filepath.Join(root, "node_modules", "pkg", "package.json"),
	}
	for _, file := range files {
		if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
			t.Fatalf("WriteFile(%q) error = %v", file, err)
		}
	}

	got, err := DiscoverVersionFiles(root)
	if err != nil {
		t.Fatalf("DiscoverVersionFiles() unexpected error: %v", err)
	}

	want := []string{
		filepath.Join(root, ".curriculum"),
		filepath.Join(root, "VERSION"),
		filepath.Join(root, "src", "nested", "App.csproj"),
		filepath.Join(root, "src", "nested", "Directory.Build.props"),
		filepath.Join(root, "src", "nested", "package.json"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DiscoverVersionFiles() = %#v, want %#v", got, want)
	}
}
