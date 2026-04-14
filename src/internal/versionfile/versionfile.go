package versionfile

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"

	"bump/internal/dotnetversion"
	"bump/internal/semver"
)

type Update struct {
	Field      string
	OldVersion string
	NewVersion string
}

type PlannedFile struct {
	Path    string
	Updates []Update
	Content []byte
}

type replacement struct {
	start int
	end   int
	text  string
	field string
	old   string
	new   string
}

func Plan(path string, data []byte, part semver.Part) (*PlannedFile, error) {
	normalized, err := normalizeEncoding(data)
	if err != nil {
		return nil, fmt.Errorf("%s: decode file encoding: %w", path, err)
	}
	data = normalized

	base := filepath.Base(path)

	switch {
	case base == "VERSION":
		return planVersionFile(path, data, part)
	case base == ".curriculum" || base == "package.json":
		return planJSONFile(path, data, part)
	case base == "Directory.Build.props" || filepath.Ext(path) == ".csproj":
		return planXMLFile(path, data, part)
	default:
		return nil, nil
	}
}

func planVersionFile(path string, data []byte, part semver.Part) (*PlannedFile, error) {
	currentRaw := strings.TrimSpace(string(data))
	current, err := semver.Parse(currentRaw)
	if err != nil {
		return nil, fmt.Errorf("%s: version must be MAJOR.MINOR.PATCH: %w", path, err)
	}

	next := current.Bump(part).String()
	content := []byte(next + detectTrailingNewline(data))
	return &PlannedFile{
		Path: path,
		Updates: []Update{{
			Field:      "version",
			OldVersion: current.String(),
			NewVersion: next,
		}},
		Content: content,
	}, nil
}

func planJSONFile(path string, data []byte, part semver.Part) (*PlannedFile, error) {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("%s: parse json: %w", path, err)
	}

	start, end, currentRaw, found, err := findTopLevelJSONStringValue(data, "version")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if !found {
		return nil, nil
	}

	current, next, err := bumpSemVerString(currentRaw, part)
	if err != nil {
		return nil, fmt.Errorf("%s: version must be MAJOR.MINOR.PATCH: %w", path, err)
	}

	content := make([]byte, 0, len(data)+(len(next)-len(currentRaw)))
	content = append(content, data[:start]...)
	content = append(content, strconv.Quote(next)...)
	content = append(content, data[end:]...)

	return &PlannedFile{
		Path: path,
		Updates: []Update{{
			Field:      "version",
			OldVersion: current,
			NewVersion: next,
		}},
		Content: content,
	}, nil
}

func planXMLFile(path string, data []byte, part semver.Part) (*PlannedFile, error) {
	if err := validateXML(data); err != nil {
		return nil, fmt.Errorf("%s: parse xml: %w", path, err)
	}

	var replacements []replacement
	for _, config := range []xmlTagConfig{
		{Tag: "PackageVersion", Requirement: "MAJOR.MINOR.PATCH", Bump: bumpSemVerString},
		{Tag: "Version", Requirement: "MAJOR.MINOR.PATCH", Bump: bumpSemVerString},
		{Tag: "VersionPrefix", Requirement: "MAJOR.MINOR.PATCH", Bump: bumpSemVerString},
		{Tag: "AssemblyVersion", Requirement: "MAJOR.MINOR.PATCH.REVISION", Bump: bumpDotNetVersionString},
		{Tag: "FileVersion", Requirement: "MAJOR.MINOR.PATCH.REVISION", Bump: bumpDotNetVersionString},
	} {
		planned, err := planXMLTag(path, data, config, part)
		if err != nil {
			return nil, err
		}
		replacements = append(replacements, planned...)
	}
	if len(replacements) == 0 {
		return nil, nil
	}

	sort.Slice(replacements, func(i, j int) bool {
		return replacements[i].start < replacements[j].start
	})

	var builder strings.Builder
	builder.Grow(len(data))
	last := 0
	updates := make([]Update, 0, len(replacements))
	for _, repl := range replacements {
		builder.Write(data[last:repl.start])
		builder.WriteString(repl.text)
		last = repl.end
		updates = append(updates, Update{
			Field:      repl.field,
			OldVersion: repl.old,
			NewVersion: repl.new,
		})
	}
	builder.Write(data[last:])

	return &PlannedFile{
		Path:    path,
		Updates: updates,
		Content: []byte(builder.String()),
	}, nil
}

type versionBumpFunc func(string, semver.Part) (string, string, error)

type xmlTagConfig struct {
	Tag         string
	Requirement string
	Bump        versionBumpFunc
}

func planXMLTag(path string, data []byte, config xmlTagConfig, part semver.Part) ([]replacement, error) {
	pattern := regexp.MustCompile(`(?s)(<\s*` + regexp.QuoteMeta(config.Tag) + `\s*>)(.*?)(<\s*/\s*` + regexp.QuoteMeta(config.Tag) + `\s*>)`)
	matches := pattern.FindAllSubmatchIndex(data, -1)
	if len(matches) == 0 {
		return nil, nil
	}

	replacements := make([]replacement, 0, len(matches))
	for _, match := range matches {
		contentStart, contentEnd := match[4], match[5]
		inner := string(data[contentStart:contentEnd])
		trimmed := strings.TrimSpace(inner)
		current, next, err := config.Bump(trimmed, part)
		if err != nil {
			return nil, fmt.Errorf("%s: %s must be %s: %w", path, config.Tag, config.Requirement, err)
		}
		replacements = append(replacements, replacement{
			start: contentStart,
			end:   contentEnd,
			text:  preserveInnerWhitespace(inner, next),
			field: config.Tag,
			old:   current,
			new:   next,
		})
	}
	return replacements, nil
}

func bumpSemVerString(raw string, part semver.Part) (string, string, error) {
	current, err := semver.Parse(raw)
	if err != nil {
		return "", "", err
	}
	next := current.Bump(part).String()
	return current.String(), next, nil
}

func bumpDotNetVersionString(raw string, part semver.Part) (string, string, error) {
	current, err := dotnetversion.Parse(raw)
	if err != nil {
		return "", "", err
	}
	next := current.Bump(part).String()
	return current.String(), next, nil
}

func validateXML(data []byte) error {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	for {
		if _, err := decoder.Token(); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}

func detectTrailingNewline(data []byte) string {
	switch {
	case bytes.HasSuffix(data, []byte("\r\n")):
		return "\r\n"
	case bytes.HasSuffix(data, []byte("\n")):
		return "\n"
	default:
		return ""
	}
}

func preserveInnerWhitespace(inner, value string) string {
	trimmedLeft := strings.TrimLeft(inner, " \t\r\n")
	left := inner[:len(inner)-len(trimmedLeft)]
	trimmedRight := strings.TrimRight(inner, " \t\r\n")
	right := inner[len(trimmedRight):]
	return left + value + right
}

func findTopLevelJSONStringValue(data []byte, key string) (int, int, string, bool, error) {
	i := skipWhitespace(data, 0)
	if i >= len(data) || data[i] != '{' {
		return 0, 0, "", false, fmt.Errorf("expected top-level JSON object")
	}
	i++

	for {
		i = skipWhitespace(data, i)
		if i >= len(data) {
			return 0, 0, "", false, fmt.Errorf("unexpected end of JSON object")
		}
		if data[i] == '}' {
			return 0, 0, "", false, nil
		}

		_, keyEnd, parsedKey, err := scanJSONString(data, i)
		if err != nil {
			return 0, 0, "", false, err
		}

		i = skipWhitespace(data, keyEnd)
		if i >= len(data) || data[i] != ':' {
			return 0, 0, "", false, fmt.Errorf("expected ':' after JSON key")
		}
		i++
		i = skipWhitespace(data, i)
		if i >= len(data) {
			return 0, 0, "", false, fmt.Errorf("missing JSON value for key %q", parsedKey)
		}

		if parsedKey == key {
			valueStart, valueEnd, value, err := scanJSONString(data, i)
			if err != nil {
				return 0, 0, "", false, fmt.Errorf("%s must be a JSON string: %w", key, err)
			}
			return valueStart, valueEnd, value, true, nil
		}

		next, err := skipJSONValue(data, i)
		if err != nil {
			return 0, 0, "", false, err
		}
		i = skipWhitespace(data, next)
		if i >= len(data) {
			return 0, 0, "", false, fmt.Errorf("unexpected end of JSON object")
		}
		if data[i] == ',' {
			i++
			continue
		}
		if data[i] == '}' {
			return 0, 0, "", false, nil
		}
		return 0, 0, "", false, fmt.Errorf("expected ',' or '}' in JSON object")
	}
}

func skipWhitespace(data []byte, i int) int {
	for i < len(data) {
		switch data[i] {
		case ' ', '\t', '\r', '\n':
			i++
		default:
			return i
		}
	}
	return i
}

func scanJSONString(data []byte, start int) (int, int, string, error) {
	if start >= len(data) || data[start] != '"' {
		return 0, 0, "", fmt.Errorf("expected JSON string")
	}

	i := start + 1
	escaped := false
	for i < len(data) {
		switch {
		case escaped:
			escaped = false
		case data[i] == '\\':
			escaped = true
		case data[i] == '"':
			raw := string(data[start : i+1])
			value, err := strconv.Unquote(raw)
			if err != nil {
				return 0, 0, "", err
			}
			return start, i + 1, value, nil
		}
		i++
	}
	return 0, 0, "", fmt.Errorf("unterminated JSON string")
}

func skipJSONValue(data []byte, start int) (int, error) {
	if start >= len(data) {
		return 0, fmt.Errorf("missing JSON value")
	}

	switch data[start] {
	case '"':
		_, end, _, err := scanJSONString(data, start)
		return end, err
	case '{', '[':
		return skipNestedJSON(data, start)
	default:
		i := start
		for i < len(data) {
			switch data[i] {
			case ',', '}', ']', ' ', '\t', '\r', '\n':
				return i, nil
			default:
				i++
			}
		}
		return i, nil
	}
}

func skipNestedJSON(data []byte, start int) (int, error) {	var stack []byte
	stack = append(stack, data[start])

	for i := start + 1; i < len(data); i++ {
		switch data[i] {
		case '"':
			_, end, _, err := scanJSONString(data, i)
			if err != nil {
				return 0, err
			}
			i = end - 1
		case '{', '[':
			stack = append(stack, data[i])
		case '}':
			if len(stack) == 0 || stack[len(stack)-1] != '{' {
				return 0, fmt.Errorf("unexpected '}' in JSON")
			}
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				return i + 1, nil
			}
		case ']':
			if len(stack) == 0 || stack[len(stack)-1] != '[' {
				return 0, fmt.Errorf("unexpected ']' in JSON")
			}
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				return i + 1, nil
			}
		}
	}

	return 0, fmt.Errorf("unterminated JSON value")
}

func normalizeEncoding(data []byte) ([]byte, error) {
	switch {
	case bytes.HasPrefix(data, []byte{0xff, 0xfe}):
		return decodeUTF16(data[2:], true)
	case bytes.HasPrefix(data, []byte{0xfe, 0xff}):
		return decodeUTF16(data[2:], false)
	case bytes.HasPrefix(data, []byte{0xef, 0xbb, 0xbf}):
		return data[3:], nil
	default:
		return data, nil
	}
}

func decodeUTF16(b []byte, littleEndian bool) ([]byte, error) {
	if len(b)%2 != 0 {
		return nil, fmt.Errorf("odd-length UTF-16 data")
	}
	u16 := make([]uint16, len(b)/2)
	for i := range u16 {
		if littleEndian {
			u16[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
		} else {
			u16[i] = uint16(b[2*i])<<8 | uint16(b[2*i+1])
		}
	}
	return []byte(string(utf16.Decode(u16))), nil
}
