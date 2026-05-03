package tickle

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Marshal serializes Go values into Tickle configuration format.
//
// The value argument may be:
//   - map[string]any
//   - map[string]X where X is one of the supported scalar types
//   - A scalar value: int64, uint64, float64, string, bool, time.Duration
//   - A slice: []int64, []uint64, []float64, []string, []bool, []time.Duration
func Marshal(value any) (string, error) {
	if value == nil {
		return "", fmt.Errorf("marshal: value is nil")
	}

	// Check for unsupported types
	if err := checkMarshalValue(value); err != nil {
		return "", err
	}

	switch v := value.(type) {
	case map[string]any:
		return formatMarshalTopLevelMap(v), nil
	default:
		return formatMarshalValue(v, ""), nil
	}
}

// checkMarshalValue validates that the value is a supported type for marshaling.
func checkMarshalValue(v any) error {
	switch val := v.(type) {
	case map[string]any:
		for _, v := range val {
			if err := checkMarshalValue(v); err != nil {
				return err
			}
		}
		return nil
	case map[string]int64, map[string]uint64, map[string]float64,
		map[string]string, map[string]bool, map[string]time.Duration:
		return nil
	case []int64, []uint64, []float64, []string, []bool, []time.Duration:
		return nil
	case int64, uint64, float64, string, bool, time.Duration:
		return nil
	default:
		return fmt.Errorf("marshal: unsupported type %T", v)
	}
}

// formatMarshalTopLevelMap formats a top-level map[string]any.
// Top-level maps are not wrapped in braces.
func formatMarshalTopLevelMap(m map[string]any) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	if len(keys) == 0 {
		return "{}"
	}

	var sb strings.Builder
	for i, k := range keys {
		v := m[k]
		sb.WriteString(formatKey(k))
		sb.WriteString(": ")
		sb.WriteString(formatMarshalValue(v, ""))
		if i < len(keys)-1 {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

// formatMarshalValue formats a value for Marshal output.
func formatMarshalValue(v any, indent string) string {
	switch val := v.(type) {
	case int64:
		return strconv.FormatInt(val, 10)
	case uint64:
		return formatUint64(val)
	case float64:
		return formatFloat64(val)
	case string:
		return formatString(val, indent)
	case bool:
		if val {
			return "true"
		}
		return "false"
	case time.Duration:
		return formatDuration(val)
	case []int64:
		return formatList(convertSlice(val), indent)
	case []uint64:
		return formatList(convertSlice(val), indent)
	case []float64:
		return formatList(convertSlice(val), indent)
	case []string:
		return formatList(convertSlice(val), indent)
	case []bool:
		return formatList(convertSlice(val), indent)
	case []time.Duration:
		return formatList(convertSlice(val), indent)
	case map[string]any:
		return formatMarshalMap(val, indent)
	case map[string]int64, map[string]uint64, map[string]float64,
		map[string]string, map[string]bool, map[string]time.Duration:
		return formatTypedMap(val, indent)
	}
	return ""
}

// formatMarshalMap formats a map[string]any as a Tickle map.
// Always wraps in braces when called as a nested value.
func formatMarshalMap(m map[string]any, indent string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	if len(keys) == 0 {
		return "{}"
	}

	blockIndent := indent + "    "

	var sb strings.Builder
	sb.WriteString("{\n")
	for _, k := range keys {
		v := m[k]
		sb.WriteString(blockIndent)
		sb.WriteString(formatKey(k))
		sb.WriteString(": ")
		sb.WriteString(formatMarshalValue(v, blockIndent))
		sb.WriteString("\n")
	}
	sb.WriteString(indent + "}")
	return sb.String()
}

// sortKeys extracts and sorts the keys from a typed map.
func sortKeys(m any) []string {
	keys := make([]string, 0)
	switch val := m.(type) {
	case map[string]int64:
		for k := range val {
			keys = append(keys, k)
		}
	case map[string]uint64:
		for k := range val {
			keys = append(keys, k)
		}
	case map[string]float64:
		for k := range val {
			keys = append(keys, k)
		}
	case map[string]string:
		for k := range val {
			keys = append(keys, k)
		}
	case map[string]bool:
		for k := range val {
			keys = append(keys, k)
		}
	case map[string]time.Duration:
		for k := range val {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}

// formatTypedMap formats a typed map (map[string]X) as a Tickle map.
// Always wraps in braces.
func formatTypedMap(m any, indent string) string {
	keys := sortKeys(m)

	if len(keys) == 0 {
		return "{}"
	}

	blockIndent := indent + "    "

	var sb strings.Builder
	sb.WriteString("{\n")
	for _, k := range keys {
		sb.WriteString(blockIndent)
		sb.WriteString(formatKey(k))
		sb.WriteString(": ")
		sb.WriteString(formatTypedMapValue(m, k, blockIndent))
		sb.WriteString("\n")
	}
	sb.WriteString(indent + "}")
	return sb.String()
}

// formatTypedMapValue formats the value for a key in a typed map.
func formatTypedMapValue(m any, key string, indent string) string {
	switch val := m.(type) {
	case map[string]int64:
		return strconv.FormatInt(val[key], 10)
	case map[string]uint64:
		return formatUint64(val[key])
	case map[string]float64:
		return formatFloat64(val[key])
	case map[string]string:
		return formatString(val[key], indent)
	case map[string]bool:
		if val[key] {
			return "true"
		}
		return "false"
	case map[string]time.Duration:
		return formatDuration(val[key])
	}
	return ""
}

// isUnquotedKey reports whether the key can be written without quotes.
// A key is unquoted if it consists solely of ASCII letters, digits, and underscores.
func isUnquotedKey(key string) bool {
	if key == "" {
		return false
	}
	for _, r := range key {
		if r > unicode.MaxASCII {
			return false
		}
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			return false
		}
	}
	return true
}

// formatKey formats a key: unquoted if possible, otherwise double-quoted.
func formatKey(key string) string {
	if isUnquotedKey(key) {
		return key
	}
	return `"` + key + `"`
}

// isSmall reports whether a value is "small" for single-line list formatting.
// A value is small if it is a number, a boolean, or a string with length < 6.
func isSmall(v any) bool {
	switch val := v.(type) {
	case int64, uint64, float64, bool:
		return true
	case string:
		return len(val) < 6
	case time.Duration:
		return false
	default:
		return false
	}
}

// formatList formats a list of any values.
func formatList(items []any, indent string) string {
	if len(items) == 0 {
		return "[]"
	}

	if needsMultiLineList(items) {
		return formatMultiLineList(items, indent)
	}

	// Single-line list
	var parts []string
	for _, item := range items {
		parts = append(parts, formatListItemValue(item, indent))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// needsMultiLineList reports whether a list needs multi-line formatting.
func needsMultiLineList(items []any) bool {
	for _, item := range items {
		if !isSmall(item) {
			return true
		}
	}
	return false
}

// formatListItemValue formats a single item for a single-line list.
// Strings are quoted, not pipe-formatted.
func formatListItemValue(v any, indent string) string {
	switch val := v.(type) {
	case int64:
		return strconv.FormatInt(val, 10)
	case uint64:
		return formatUint64(val)
	case float64:
		return formatFloat64(val)
	case string:
		// For single-line lists, strings are quoted
		return `"` + escapeQuotedString(val) + `"`
	case bool:
		if val {
			return "true"
		}
		return "false"
	case time.Duration:
		return formatDuration(val)
	default:
		return ""
	}
}

// formatValue formats a scalar value (used in map entries and list items).
func formatValue(v any, indent string) string {
	switch val := v.(type) {
	case int64:
		return strconv.FormatInt(val, 10)
	case uint64:
		return formatUint64(val)
	case float64:
		return formatFloat64(val)
	case string:
		return formatString(val, indent)
	case bool:
		if val {
			return "true"
		}
		return "false"
	case time.Duration:
		return formatDuration(val)
	default:
		return ""
	}
}

// formatUint64 formats a uint64 with the 0d prefix.
func formatUint64(v uint64) string {
	return "0d" + strconv.FormatUint(v, 10)
}

// formatFloat64 formats a float64 with a decimal point.
func formatFloat64(v float64) string {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}

// formatDuration formats a time.Duration with its time unit suffix.
func formatDuration(d time.Duration) string {
	nanos := d.Nanoseconds()

	if nanos == 0 {
		return "0ns"
	}
	if nanos%time.Hour.Nanoseconds() == 0 {
		return strconv.FormatInt(nanos/time.Hour.Nanoseconds(), 10) + "h"
	}
	if nanos%time.Minute.Nanoseconds() == 0 {
		return strconv.FormatInt(nanos/time.Minute.Nanoseconds(), 10) + "m"
	}
	if nanos%time.Second.Nanoseconds() == 0 {
		return strconv.FormatInt(nanos/time.Second.Nanoseconds(), 10) + "s"
	}
	if nanos%time.Millisecond.Nanoseconds() == 0 {
		return strconv.FormatInt(nanos/time.Millisecond.Nanoseconds(), 10) + "ms"
	}
	if nanos%time.Microsecond.Nanoseconds() == 0 {
		return strconv.FormatInt(nanos/time.Microsecond.Nanoseconds(), 10) + "us"
	}
	return strconv.FormatInt(nanos, 10) + "ns"
}

// formatString formats a string value.
func formatString(s string, indent string) string {
	// Check if the string contains newlines
	if strings.Contains(s, "\n") {
		return formatRawStringBlock(s, indent)
	}

	// Empty string or leading/trailing whitespace → quoted string
	if s == "" || hasLeadingOrTrailingSpace(s) {
		return `"` + escapeQuotedString(s) + `"`
	}

	// Normal string → pipe string
	return "| " + s
}

// hasLeadingOrTrailingSpace reports whether the string has leading or trailing space.
func hasLeadingOrTrailingSpace(s string) bool {
	if len(s) == 0 {
		return false
	}
	first, _ := utf8.DecodeRuneInString(s)
	last, _ := utf8.DecodeLastRuneInString(s)
	return unicode.IsSpace(first) || unicode.IsSpace(last)
}

// formatRawStringBlock formats a string with newlines as a raw string block.
func formatRawStringBlock(s string, indent string) string {
	lines := strings.Split(s, "\n")

	// The base indentation for the ~~~ lines is indent + "    " (4 spaces)
	blockIndent := indent + "    "

	// Remove trailing newline from the last element if present
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	var sb strings.Builder
	sb.WriteString("~~~\n")
	for _, line := range lines {
		if line == "" {
			sb.WriteString("\n")
		} else {
			sb.WriteString(blockIndent + line + "\n")
		}
	}
	sb.WriteString(blockIndent + "~~~")
	return sb.String()
}

// escapeQuotedString escapes a string for use in double quotes.
func escapeQuotedString(s string) string {
	var sb strings.Builder
	for _, r := range s {
		switch r {
		case '"':
			sb.WriteString(`\"`)
		case '\\':
			sb.WriteString(`\\`)
		case '\n':
			sb.WriteString(`\n`)
		case '\r':
			sb.WriteString(`\r`)
		case '\t':
			sb.WriteString(`\t`)
		default:
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

// formatMultiLineList formats a list with one item per line.
func formatMultiLineList(items []any, indent string) string {
	blockIndent := indent + "    "

	var sb strings.Builder
	sb.WriteString("[\n")
	for _, item := range items {
		sb.WriteString(blockIndent)
		sb.WriteString(formatListItem(item, blockIndent))
		sb.WriteString("\n")
	}
	sb.WriteString(indent + "]")
	return sb.String()
}

// formatListItem formats a single list item.
func formatListItem(v any, indent string) string {
	switch val := v.(type) {
	case int64:
		return strconv.FormatInt(val, 10)
	case uint64:
		return formatUint64(val)
	case float64:
		return formatFloat64(val)
	case string:
		return formatString(val, indent)
	case bool:
		if val {
			return "true"
		}
		return "false"
	case time.Duration:
		return formatDuration(val)
	case []int64:
		return formatList(convertSlice(val), indent)
	case []uint64:
		return formatList(convertSlice(val), indent)
	case []float64:
		return formatList(convertSlice(val), indent)
	case []string:
		return formatList(convertSlice(val), indent)
	case []bool:
		return formatList(convertSlice(val), indent)
	case []time.Duration:
		return formatList(convertSlice(val), indent)
	case map[string]any:
		return formatMap(val, indent)
	case map[string]int64, map[string]uint64, map[string]float64,
		map[string]string, map[string]bool, map[string]time.Duration:
		return formatTypedMap(val, indent)
	default:
		return ""
	}
}

// convertSlice converts a typed slice to []any.
func convertSlice[T any](s []T) []any {
	result := make([]any, len(s))
	for i, v := range s {
		result[i] = v
	}
	return result
}

// formatMap formats a map[string]any as a Tickle map (used for nested maps).
func formatMap(m map[string]any, indent string) string {
	if len(m) == 0 {
		return "{}"
	}

	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	blockIndent := indent + "    "

	var sb strings.Builder
	sb.WriteString("{\n")
	for _, k := range keys {
		v := m[k]
		sb.WriteString(blockIndent)
		sb.WriteString(formatKey(k))
		sb.WriteString(": ")
		sb.WriteString(formatMapValue(v, blockIndent))
		sb.WriteString("\n")
	}
	sb.WriteString(indent + "}")
	return sb.String()
}

// formatMapValue formats the value part of a map entry.
func formatMapValue(v any, indent string) string {
	switch val := v.(type) {
	case int64:
		return strconv.FormatInt(val, 10)
	case uint64:
		return formatUint64(val)
	case float64:
		return formatFloat64(val)
	case string:
		return formatString(val, indent)
	case bool:
		if val {
			return "true"
		}
		return "false"
	case time.Duration:
		return formatDuration(val)
	case []int64:
		return formatList(convertSlice(val), indent)
	case []uint64:
		return formatList(convertSlice(val), indent)
	case []float64:
		return formatList(convertSlice(val), indent)
	case []string:
		return formatList(convertSlice(val), indent)
	case []bool:
		return formatList(convertSlice(val), indent)
	case []time.Duration:
		return formatList(convertSlice(val), indent)
	case map[string]any:
		return formatMap(val, indent)
	case map[string]int64, map[string]uint64, map[string]float64,
		map[string]string, map[string]bool, map[string]time.Duration:
		return formatTypedMap(val, indent)
	default:
		return ""
	}
}
