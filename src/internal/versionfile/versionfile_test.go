package versionfile

import (
	"strings"
	"testing"

	"bump/internal/semver"
)

func TestPlanVersionFile(t *testing.T) {
	planned, err := Plan("VERSION", []byte("1.2.3\n"), semver.PartMinor)
	if err != nil {
		t.Fatalf("Plan() unexpected error: %v", err)
	}
	if got := string(planned.Content); got != "1.3.0\n" {
		t.Fatalf("planned content = %q, want %q", got, "1.3.0\n")
	}
}

func TestPlanJSONFilePreservesFormatting(t *testing.T) {
	input := []byte("{\n  \"name\": \"demo\",\n  \"version\": \"1.2.3\",\n  \"nested\": {\"version\": \"9.9.9\"}\n}\n")
	planned, err := Plan("package.json", input, semver.PartPatch)
	if err != nil {
		t.Fatalf("Plan() unexpected error: %v", err)
	}

	got := string(planned.Content)
	if !strings.Contains(got, "\"version\": \"1.2.4\"") {
		t.Fatalf("planned content = %q, missing bumped top-level version", got)
	}
	if !strings.Contains(got, "\"nested\": {\"version\": \"9.9.9\"}") {
		t.Fatalf("planned content = %q, nested version should be preserved", got)
	}
}

func TestPlanJSONFileMissingVersionIgnored(t *testing.T) {
	planned, err := Plan(".curriculum", []byte("{\"skills\":[],\"dependencies\":[]}"), semver.PartPatch)
	if err != nil {
		t.Fatalf("Plan() unexpected error: %v", err)
	}
	if planned != nil {
		t.Fatalf("Plan() = %#v, want nil", planned)
	}
}

func TestPlanJSONFileInvalidVersionFails(t *testing.T) {
	_, err := Plan("package.json", []byte("{\"version\":\"1.2\"}"), semver.PartPatch)
	if err == nil {
		t.Fatal("Plan() expected error for invalid semantic version")
	}
}

func TestPlanXMLFileUpdatesKnownElements(t *testing.T) {
	input := []byte("<Project>\n  <PropertyGroup>\n    <Version>1.2.3</Version>\n    <PackageVersion>2.3.4</PackageVersion>\n  </PropertyGroup>\n</Project>\n")
	planned, err := Plan("App.csproj", input, semver.PartMajor)
	if err != nil {
		t.Fatalf("Plan() unexpected error: %v", err)
	}

	got := string(planned.Content)
	if !strings.Contains(got, "<Version>2.0.0</Version>") {
		t.Fatalf("planned content = %q, missing updated Version element", got)
	}
	if !strings.Contains(got, "<PackageVersion>3.0.0</PackageVersion>") {
		t.Fatalf("planned content = %q, missing updated PackageVersion element", got)
	}
}

func TestPlanXMLFileInvalidVersionFails(t *testing.T) {
	input := []byte("<Project><PropertyGroup><Version>1.2</Version></PropertyGroup></Project>")
	_, err := Plan("Directory.Build.props", input, semver.PartPatch)
	if err == nil {
		t.Fatal("Plan() expected error for invalid xml semantic version")
	}
}
