package repo

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

var skippedDirs = map[string]struct{}{
	".agents":      {},
	".git":         {},
	"bin":          {},
	"dist":         {},
	"node_modules": {},
	"obj":          {},
	"vendor":       {},
}

func FindRoot(startDir string) (string, error) {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return "", fmt.Errorf("resolve path: %w", err)
	}

	for {
		if exists(filepath.Join(dir, ".git")) {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no Git repository found from %s", startDir)
		}
		dir = parent
	}
}

func DiscoverVersionFiles(root string) ([]string, error) {
	var paths []string

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if entry.IsDir() {
			if path != root {
				if _, skip := skippedDirs[entry.Name()]; skip {
					return filepath.SkipDir
				}
			}
			return nil
		}

		if IsSupportedFile(path) {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Strings(paths)
	return paths, nil
}

func IsSupportedFile(path string) bool {
	base := filepath.Base(path)
	if base == "VERSION" || base == ".curriculum" || base == "package.json" || base == "Directory.Build.props" {
		return true
	}
	return filepath.Ext(path) == ".csproj"
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
