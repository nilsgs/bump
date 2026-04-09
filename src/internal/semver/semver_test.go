package semver

import "testing"

func TestParseValid(t *testing.T) {
	got, err := Parse("1.20.300")
	if err != nil {
		t.Fatalf("Parse() unexpected error: %v", err)
	}

	want := Version{Major: 1, Minor: 20, Patch: 300}
	if got != want {
		t.Fatalf("Parse() = %#v, want %#v", got, want)
	}
}

func TestParseInvalid(t *testing.T) {
	tests := []string{
		"",
		"1",
		"1.2",
		"1.2.3.4",
		"v1.2.3",
		"1.2.beta",
		"01.2.3",
		"1.02.3",
		"1.2.03",
		"1.2.3-beta",
	}

	for _, input := range tests {
		if _, err := Parse(input); err == nil {
			t.Fatalf("Parse(%q) expected error", input)
		}
	}
}

func TestBump(t *testing.T) {
	base := Version{Major: 1, Minor: 2, Patch: 3}

	if got := base.Bump(PartPatch).String(); got != "1.2.4" {
		t.Fatalf("patch bump = %q, want %q", got, "1.2.4")
	}
	if got := base.Bump(PartMinor).String(); got != "1.3.0" {
		t.Fatalf("minor bump = %q, want %q", got, "1.3.0")
	}
	if got := base.Bump(PartMajor).String(); got != "2.0.0" {
		t.Fatalf("major bump = %q, want %q", got, "2.0.0")
	}
}
