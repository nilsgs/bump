package bump

import (
	"fmt"
	"os"

	"bump/internal/repo"
	"bump/internal/semver"
	"bump/internal/versionfile"
)

type Result struct {
	Root    string
	Changes []*versionfile.PlannedFile
}

func Run(startDir string, part semver.Part) (*Result, error) {
	root, err := repo.FindRoot(startDir)
	if err != nil {
		return nil, err
	}

	paths, err := repo.DiscoverVersionFiles(root)
	if err != nil {
		return nil, fmt.Errorf("discover version files: %w", err)
	}

	changes := make([]*versionfile.PlannedFile, 0, len(paths))
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}

		planned, err := versionfile.Plan(path, data, part)
		if err != nil {
			return nil, err
		}
		if planned != nil {
			changes = append(changes, planned)
		}
	}

	if len(changes) == 0 {
		return nil, fmt.Errorf("no supported version fields found")
	}

	for _, change := range changes {
		if err := os.WriteFile(change.Path, change.Content, 0o644); err != nil {
			return nil, fmt.Errorf("write %s: %w", change.Path, err)
		}
	}

	return &Result{
		Root:    root,
		Changes: changes,
	}, nil
}
