package gitutil

import (
	"path/filepath"
	"strings"
	"testing"

	"bump/internal/versionfile"
)

func TestBuildCommitMessageSingleVersion(t *testing.T) {
	root := t.TempDir()
	changes := []*versionfile.PlannedFile{
		{
			Path: filepath.Join(root, "VERSION"),
			Updates: []versionfile.Update{{
				Field:      "version",
				OldVersion: "1.2.3",
				NewVersion: "1.2.4",
			}},
		},
	}

	subject, body := buildCommitMessage(root, changes)

	if subject != "Bump version to 1.2.4" {
		t.Fatalf("subject = %q, want %q", subject, "Bump version to 1.2.4")
	}
	if body != "VERSION (version): 1.2.3 -> 1.2.4" {
		t.Fatalf("body = %q", body)
	}
}

func TestBuildCommitMessageMixedVersions(t *testing.T) {
	root := t.TempDir()
	changes := []*versionfile.PlannedFile{
		{
			Path: filepath.Join(root, "VERSION"),
			Updates: []versionfile.Update{{
				Field:      "version",
				OldVersion: "1.2.3",
				NewVersion: "1.2.4",
			}},
		},
		{
			Path: filepath.Join(root, "Directory.Build.props"),
			Updates: []versionfile.Update{{
				Field:      "AssemblyVersion",
				OldVersion: "0.5.1.0",
				NewVersion: "0.5.2.0",
			}},
		},
	}

	subject, body := buildCommitMessage(root, changes)

	if subject != "Bump versions" {
		t.Fatalf("subject = %q, want %q", subject, "Bump versions")
	}
	if !strings.Contains(body, "VERSION (version): 1.2.3 -> 1.2.4") {
		t.Fatalf("body = %q, missing VERSION line", body)
	}
	if !strings.Contains(body, "Directory.Build.props (AssemblyVersion): 0.5.1.0 -> 0.5.2.0") {
		t.Fatalf("body = %q, missing AssemblyVersion line", body)
	}
}
