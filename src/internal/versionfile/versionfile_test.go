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
	input := []byte("<Project>\n  <PropertyGroup>\n    <Version>1.2.3</Version>\n    <PackageVersion>2.3.4</PackageVersion>\n    <AssemblyVersion>0.5.1.0</AssemblyVersion>\n    <FileVersion>\n      0.5.1.0\n    </FileVersion>\n  </PropertyGroup>\n</Project>\n")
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
	if !strings.Contains(got, "<AssemblyVersion>1.0.0.0</AssemblyVersion>") {
		t.Fatalf("planned content = %q, missing updated AssemblyVersion element", got)
	}
	if !strings.Contains(got, "<FileVersion>\n      1.0.0.0\n    </FileVersion>") {
		t.Fatalf("planned content = %q, missing updated FileVersion element with preserved whitespace", got)
	}
}

func TestPlanXMLFileInvalidVersionFails(t *testing.T) {
	input := []byte("<Project><PropertyGroup><Version>1.2</Version></PropertyGroup></Project>")
	_, err := Plan("Directory.Build.props", input, semver.PartPatch)
	if err == nil {
		t.Fatal("Plan() expected error for invalid xml semantic version")
	}
}

func TestPlanXMLFileInvalidDotNetVersionFails(t *testing.T) {
	input := []byte("<Project><PropertyGroup><AssemblyVersion>1.2.3</AssemblyVersion></PropertyGroup></Project>")
	_, err := Plan("Directory.Build.props", input, semver.PartPatch)
	if err == nil {
		t.Fatal("Plan() expected error for invalid .NET version")
	}
	if !strings.Contains(err.Error(), "AssemblyVersion must be MAJOR.MINOR.PATCH.REVISION") {
		t.Fatalf("Plan() error = %q, missing .NET version requirement", err)
	}
}

func TestPlanVersionFileUTF16LE(t *testing.T) {
	// UTF-16 LE encoding of "1.2.3\n": BOM \xff\xfe, then each ASCII char as low byte + \x00
	content := []byte{0xff, 0xfe, '1', 0, '.', 0, '2', 0, '.', 0, '3', 0, '\n', 0}
	planned, err := Plan("VERSION", content, semver.PartPatch)
	if err != nil {
		t.Fatalf("Plan() unexpected error: %v", err)
	}
	if got := string(planned.Content); got != "1.2.4\n" {
		t.Fatalf("planned content = %q, want %q", got, "1.2.4\n")
	}
}

func TestPlanVersionFileUTF16BE(t *testing.T) {
	// UTF-16 BE encoding of "1.2.3\n": BOM \xfe\xff, then each ASCII char as \x00 + high byte
	content := []byte{0xfe, 0xff, 0, '1', 0, '.', 0, '2', 0, '.', 0, '3', 0, '\n'}
	planned, err := Plan("VERSION", content, semver.PartPatch)
	if err != nil {
		t.Fatalf("Plan() unexpected error: %v", err)
	}
	if got := string(planned.Content); got != "1.2.4\n" {
		t.Fatalf("planned content = %q, want %q", got, "1.2.4\n")
	}
}

func TestPlanVersionFileUTF8BOM(t *testing.T) {
	// UTF-8 BOM \xef\xbb\xbf followed by plain UTF-8 content
	content := []byte{0xef, 0xbb, 0xbf, '1', '.', '2', '.', '3', '\n'}
	planned, err := Plan("VERSION", content, semver.PartPatch)
	if err != nil {
		t.Fatalf("Plan() unexpected error: %v", err)
	}
	if got := string(planned.Content); got != "1.2.4\n" {
		t.Fatalf("planned content = %q, want %q", got, "1.2.4\n")
	}
}
