package dotnetversion

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"bump/internal/semver"
)

type Version struct {
	Major    int
	Minor    int
	Patch    int
	Revision int
}

func Parse(raw string) (Version, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 4 {
		return Version{}, fmt.Errorf("invalid .NET version %q", raw)
	}

	values := [4]int{}
	for i, part := range parts {
		n, err := parseNumber(part)
		if err != nil {
			return Version{}, err
		}
		values[i] = n
	}

	return Version{
		Major:    values[0],
		Minor:    values[1],
		Patch:    values[2],
		Revision: values[3],
	}, nil
}

func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d.%d", v.Major, v.Minor, v.Patch, v.Revision)
}

func (v Version) Bump(part semver.Part) Version {
	switch part {
	case semver.PartMajor:
		return Version{Major: v.Major + 1}
	case semver.PartMinor:
		return Version{Major: v.Major, Minor: v.Minor + 1}
	default:
		return Version{Major: v.Major, Minor: v.Minor, Patch: v.Patch + 1}
	}
}

func parseNumber(raw string) (int, error) {
	if raw == "" {
		return 0, fmt.Errorf("invalid .NET version component %q", raw)
	}
	if len(raw) > 1 && raw[0] == '0' {
		return 0, fmt.Errorf("invalid .NET version component %q", raw)
	}
	for _, r := range raw {
		if !unicode.IsDigit(r) {
			return 0, fmt.Errorf("invalid .NET version component %q", raw)
		}
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid .NET version component %q", raw)
	}
	return n, nil
}
