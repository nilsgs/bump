package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"bump/internal/bump"
	"bump/internal/semver"

	"github.com/spf13/cobra"
)

var (
	// Set via -ldflags at build time.
	version = "dev"
	commit  = "none"
)

func NewRootCmd() *cobra.Command {
	var patch bool
	var minor bool
	var major bool

	root := &cobra.Command{
		Use:           "bump",
		Short:         "Bump semantic versions in a repository",
		Long:          "bump scans the nearest Git repository for known version files and increments each supported semantic version field in place.",
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			part, err := resolvePart(patch, minor, major)
			if err != nil {
				return err
			}

			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}

			result, err := bump.Run(cwd, part)
			if err != nil {
				return err
			}

			printResult(cmd.OutOrStdout(), result)
			return nil
		},
	}

	root.Version = version + "+" + commit
	root.SetVersionTemplate("{{.Version}}\n")
	root.Flags().BoolVar(&patch, "patch", false, "increment the patch version (default)")
	root.Flags().BoolVar(&minor, "minor", false, "increment the minor version")
	root.Flags().BoolVar(&major, "major", false, "increment the major version")

	return root
}

func Execute() {
	if err := NewRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func resolvePart(patch, minor, major bool) (semver.Part, error) {
	flags := 0
	if patch {
		flags++
	}
	if minor {
		flags++
	}
	if major {
		flags++
	}

	if flags > 1 {
		return semver.PartPatch, fmt.Errorf("exactly one bump flag can be set")
	}
	if minor {
		return semver.PartMinor, nil
	}
	if major {
		return semver.PartMajor, nil
	}
	return semver.PartPatch, nil
}

func printResult(w io.Writer, result *bump.Result) {
	fieldCount := 0
	for _, change := range result.Changes {
		relPath, err := filepath.Rel(result.Root, change.Path)
		if err != nil {
			relPath = change.Path
		}

		for _, update := range change.Updates {
			fieldCount++
			fmt.Fprintf(w, "%s (%s): %s -> %s\n", relPath, update.Field, update.OldVersion, update.NewVersion)
		}
	}

	fmt.Fprintf(w, "Updated %d version fields in %d files.\n", fieldCount, len(result.Changes))
}
