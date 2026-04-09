package bump

import (
	"os"
	"path/filepath"
	"testing"

	"bump/internal/semver"
)

func TestRunUpdatesMultipleFiles(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "VERSION"), []byte("1.2.3\n"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, ".curriculum"), []byte("{\"version\":\"2.3.4\",\"skills\":[],\"dependencies\":[]}"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "Directory.Build.props"), []byte("<Project><PropertyGroup><AssemblyVersion>0.5.1.0</AssemblyVersion><FileVersion>0.5.1.0</FileVersion></PropertyGroup></Project>"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	result, err := Run(root, semver.PartPatch)
	if err != nil {
		t.Fatalf("Run() unexpected error: %v", err)
	}
	if len(result.Changes) != 3 {
		t.Fatalf("len(result.Changes) = %d, want %d", len(result.Changes), 3)
	}

	versionData, err := os.ReadFile(filepath.Join(root, "VERSION"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if got := string(versionData); got != "1.2.4\n" {
		t.Fatalf("VERSION = %q, want %q", got, "1.2.4\n")
	}

	propsData, err := os.ReadFile(filepath.Join(root, "Directory.Build.props"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	props := string(propsData)
	if props != "<Project><PropertyGroup><AssemblyVersion>0.5.2.0</AssemblyVersion><FileVersion>0.5.2.0</FileVersion></PropertyGroup></Project>" {
		t.Fatalf("Directory.Build.props = %q", props)
	}
}

func TestRunFailsWithoutPartialWrites(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "VERSION"), []byte("1.2.3\n"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "Directory.Build.props"), []byte("<Project><PropertyGroup><Version>1.2</Version></PropertyGroup></Project>"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := Run(root, semver.PartPatch)
	if err == nil {
		t.Fatal("Run() expected error")
	}

	data, readErr := os.ReadFile(filepath.Join(root, "VERSION"))
	if readErr != nil {
		t.Fatalf("ReadFile() error = %v", readErr)
	}
	if got := string(data); got != "1.2.3\n" {
		t.Fatalf("VERSION = %q, want %q", got, "1.2.3\n")
	}
}
