package semver

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

type Part int

const (
	PartPatch Part = iota
	PartMinor
	PartMajor
)

type Version struct {
	Major int
	Minor int
	Patch int
}

func Parse(raw string) (Version, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return Version{}, fmt.Errorf("invalid semantic version %q", raw)
	}

	values := [3]int{}
	for i, part := range parts {
		n, err := parseNumber(part)
		if err != nil {
			return Version{}, err
		}
		values[i] = n
	}

	return Version{
		Major: values[0],
		Minor: values[1],
		Patch: values[2],
	}, nil
}

func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

func (v Version) Bump(part Part) Version {
	switch part {
	case PartMajor:
		return Version{Major: v.Major + 1}
	case PartMinor:
		return Version{Major: v.Major, Minor: v.Minor + 1}
	default:
		return Version{Major: v.Major, Minor: v.Minor, Patch: v.Patch + 1}
	}
}

func parseNumber(raw string) (int, error) {
	if raw == "" {
		return 0, fmt.Errorf("invalid semantic version component %q", raw)
	}
	if len(raw) > 1 && raw[0] == '0' {
		return 0, fmt.Errorf("invalid semantic version component %q", raw)
	}
	for _, r := range raw {
		if !unicode.IsDigit(r) {
			return 0, fmt.Errorf("invalid semantic version component %q", raw)
		}
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid semantic version component %q", raw)
	}
	return n, nil
}
