package gitutil

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"bump/internal/versionfile"
)

func EnsureClean(root string) error {
	output, err := runGit(root, "status", "--short")
	if err != nil {
		return err
	}
	if strings.TrimSpace(output) == "" {
		return nil
	}

	return fmt.Errorf("working tree is not clean; --commit requires no pre-existing changes:\n%s", output)
}

func Commit(root string, changes []*versionfile.PlannedFile) (string, error) {
	paths := changedPaths(root, changes)
	if len(paths) == 0 {
		return "", fmt.Errorf("no changed files to commit")
	}

	subject, body := buildCommitMessage(root, changes)
	addArgs := append([]string{"add", "--"}, paths...)
	if _, err := runGit(root, addArgs...); err != nil {
		return "", err
	}
	if _, err := runGit(root, "commit", "-m", subject, "-m", body); err != nil {
		return "", err
	}

	return subject, nil
}

func buildCommitMessage(root string, changes []*versionfile.PlannedFile) (string, string) {
	var versions []string
	var lines []string

	for _, change := range changes {
		relPath, err := filepath.Rel(root, change.Path)
		if err != nil {
			relPath = change.Path
		}

		for _, update := range change.Updates {
			versions = append(versions, update.NewVersion)
			lines = append(lines, fmt.Sprintf("%s (%s): %s -> %s", relPath, update.Field, update.OldVersion, update.NewVersion))
		}
	}

	subject := "Bump versions"
	if len(versions) > 0 && allSame(versions) {
		subject = fmt.Sprintf("Bump version to %s", versions[0])
	}

	return subject, strings.Join(lines, "\n")
}

func changedPaths(root string, changes []*versionfile.PlannedFile) []string {
	seen := map[string]struct{}{}
	paths := make([]string, 0, len(changes))

	for _, change := range changes {
		relPath, err := filepath.Rel(root, change.Path)
		if err != nil {
			relPath = change.Path
		}
		if _, exists := seen[relPath]; exists {
			continue
		}
		seen[relPath] = struct{}{}
		paths = append(paths, relPath)
	}

	slices.Sort(paths)
	return paths
}

func allSame(values []string) bool {
	for i := 1; i < len(values); i++ {
		if values[i] != values[0] {
			return false
		}
	}
	return true
}

func runGit(root string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = root

	output, err := cmd.CombinedOutput()
	trimmed := strings.TrimSpace(string(output))
	if err != nil {
		if trimmed == "" {
			return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
		}
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, trimmed)
	}

	return trimmed, nil
}
