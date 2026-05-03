package tickle

import (
	"strings"
	"testing"
	"time"
)

func TestMarshalSimpleMap(t *testing.T) {
	m := map[string]any{
		"key1": "some string",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "key1: | some string"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalNilValue(t *testing.T) {
	_, err := Marshal(nil)
	if err == nil {
		t.Fatal("expected error for nil value")
	}
}

func TestMarshalUnsupportedType(t *testing.T) {
	ch := make(chan int)
	_, err := Marshal(ch)
	if err == nil {
		t.Fatal("expected error for unsupported type")
	}
}

func TestMarshalInt64(t *testing.T) {
	result, err := Marshal(int64(42))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "42" {
		t.Errorf("expected 42, got %q", result)
	}
}

func TestMarshalUint64(t *testing.T) {
	result, err := Marshal(uint64(42))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "0d42" {
		t.Errorf("expected 0d42, got %q", result)
	}
}

func TestMarshalFloat64(t *testing.T) {
	result, err := Marshal(float64(3.14))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "3.14" {
		t.Errorf("expected 3.14, got %q", result)
	}
}

func TestMarshalFloat64Integer(t *testing.T) {
	result, err := Marshal(float64(3))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "3.0" {
		t.Errorf("expected 3.0, got %q", result)
	}
}

func TestMarshalBool(t *testing.T) {
	result, err := Marshal(true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "true" {
		t.Errorf("expected true, got %q", result)
	}

	result, err = Marshal(false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "false" {
		t.Errorf("expected false, got %q", result)
	}
}

func TestMarshalDuration(t *testing.T) {
	tests := []struct {
		input    time.Duration
		expected string
	}{
		{30 * time.Minute, "30m"},
		{1 * time.Hour, "1h"},
		{500 * time.Millisecond, "500ms"},
		{1 * time.Second, "1s"},
		{1 * time.Minute, "1m"},
		{1 * time.Nanosecond, "1ns"},
		{1 * time.Microsecond, "1us"},
	}

	for _, tt := range tests {
		result, err := Marshal(tt.input)
		if err != nil {
			t.Fatalf("%v: unexpected error: %v", tt.input, err)
		}
		if result != tt.expected {
			t.Errorf("%v: expected %q, got %q", tt.input, tt.expected, result)
		}
	}
}

func TestMarshalEmptyMap(t *testing.T) {
	m := map[string]any{}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "{}" {
		t.Errorf("expected {}, got %q", result)
	}
}

func TestMarshalEmptyList(t *testing.T) {
	result, err := Marshal([]int64{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "[]" {
		t.Errorf("expected [], got %q", result)
	}
}

func TestMarshalSingleLineList(t *testing.T) {
	result, err := Marshal([]int64{1, 2, 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "[1, 2, 3]" {
		t.Errorf("expected [1, 2, 3], got %q", result)
	}
}

func TestMarshalMultiLineList(t *testing.T) {
	items := []string{"some long string 1", "some long string 2"}
	result, err := Marshal(items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "[\n    | some long string 1\n    | some long string 2\n]"
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalQuotedKey(t *testing.T) {
	m := map[string]any{
		"2nd*key": "value",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(result, `"2nd*key":`) {
		t.Errorf("expected quoted key, got %q", result)
	}
}

func TestMarshalHyphenatedKey(t *testing.T) {
	m := map[string]any{
		"a-map": map[string]any{
			"k1": "v1",
		},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `"a-map": {
    k1: | v1
}`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalRawStringBlock(t *testing.T) {
	m := map[string]any{
		"key": "line 1\nline2\nline3",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `key: ~~~
    line 1
    line2
    line3
    ~~~`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalRawStringBlockWithTrailingNewline(t *testing.T) {
	m := map[string]any{
		"key": "line 1\nline2\nline3\n",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `key: ~~~
    line 1
    line2
    line3
    ~~~`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalEmptyString(t *testing.T) {
	m := map[string]any{
		"key": "",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `key: ""`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalStringWithLeadingSpace(t *testing.T) {
	m := map[string]any{
		"key": " hello",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `key: " hello"`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalStringWithTrailingSpace(t *testing.T) {
	m := map[string]any{
		"key": "hello ",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `key: "hello "`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalMapSortedKeys(t *testing.T) {
	m := map[string]any{
		"z": int64(1),
		"a": int64(2),
		"m": int64(3),
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Keys should be sorted: a, m, z
	if !strings.HasPrefix(result, "a:") {
		t.Errorf("expected sorted keys starting with 'a:', got %q", result)
	}
}

func TestMarshalNestedMap(t *testing.T) {
	m := map[string]any{
		"outer": map[string]any{
			"inner": "value",
		},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `outer: {
    inner: | value
}`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalTypedMap(t *testing.T) {
	m := map[string]int64{
		"z": 1,
		"a": 2,
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `{
    a: 2
    z: 1
}`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalTypedMapString(t *testing.T) {
	m := map[string]string{
		"key": "value",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `{
    key: | value
}`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalTypedMapBool(t *testing.T) {
	m := map[string]bool{
		"enabled":  true,
		"disabled": false,
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `{
    disabled: false
    enabled: true
}`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalTypedMapFloat64(t *testing.T) {
	m := map[string]float64{
		"pi": 3.14,
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `{
    pi: 3.14
}`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalTypedMapDuration(t *testing.T) {
	m := map[string]time.Duration{
		"timeout": 30 * time.Minute,
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `{
    timeout: 30m
}`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalTypedMapUint64(t *testing.T) {
	m := map[string]uint64{
		"count": 42,
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `{
    count: 0d42
}`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalListWithBooleans(t *testing.T) {
	items := []bool{true, false}
	result, err := Marshal(items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "[true, false]" {
		t.Errorf("expected [true, false], got %q", result)
	}
}

func TestMarshalListWithStrings(t *testing.T) {
	items := []string{"a", "bb", "ccc"}
	result, err := Marshal(items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != `["a", "bb", "ccc"]` {
		t.Errorf("expected [\"a\", \"bb\", \"ccc\"], got %q", result)
	}
}

func TestMarshalListWithLongStrings(t *testing.T) {
	items := []string{"hello", "world!!"}
	result, err := Marshal(items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// "hello" has length 5 (small), "world!!" has length 7 (not small) → multi-line
	expected := "[\n    | hello\n    | world!!\n]"
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalListWithDuration(t *testing.T) {
	items := []time.Duration{1 * time.Second, 2 * time.Second}
	result, err := Marshal(items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "[\n    1s\n    2s\n]"
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalListWithUint64(t *testing.T) {
	items := []uint64{1, 2, 3}
	result, err := Marshal(items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "[0d1, 0d2, 0d3]"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalListWithFloat64(t *testing.T) {
	items := []float64{1.0, 2.0}
	result, err := Marshal(items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "[1.0, 2.0]"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalMapWithMixedTypes(t *testing.T) {
	m := map[string]any{
		"key1":         "some string",
		"2nd*key":      "line 1\nline2\nline3",
		"a_list":       []int64{1, 2, 3},
		"another_list": []string{"some long string 1", "some long string 2"},
		"a-map": map[string]any{
			"k1": "v1",
		},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify the output contains expected parts
	if !strings.Contains(result, `"2nd*key": ~~~`) {
		t.Errorf("missing quoted key in %q", result)
	}
	if !strings.Contains(result, "a_list: [1, 2, 3]") {
		t.Errorf("missing list in %q", result)
	}
	if !strings.Contains(result, `"a-map": {`) {
		t.Errorf("missing nested map in %q", result)
	}
}

func TestMarshalNoTrailingNewline(t *testing.T) {
	m := map[string]any{
		"key": "value",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.HasSuffix(result, "\n") {
		t.Error("expected no trailing newline")
	}
}

func TestMarshalMapWithEmptyNestedMap(t *testing.T) {
	m := map[string]any{
		"empty": map[string]any{},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `empty: {}`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalMapWithDuration(t *testing.T) {
	m := map[string]any{
		"timeout": 30 * time.Minute,
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "timeout: 30m"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalMapWithNegativeInt(t *testing.T) {
	m := map[string]any{
		"negative": int64(-42),
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "negative: -42"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalMapWithUint64(t *testing.T) {
	m := map[string]any{
		"count": uint64(255),
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "count: 0d255"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalListWithInt64(t *testing.T) {
	items := []int64{1, 2, 3}
	result, err := Marshal(items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "[1, 2, 3]"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalListWithFloat64SingleLine(t *testing.T) {
	items := []float64{1.5, 2.5, 3.5}
	result, err := Marshal(items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "[1.5, 2.5, 3.5]"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalListWithBool(t *testing.T) {
	items := []bool{true, false, true}
	result, err := Marshal(items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "[true, false, true]"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalMapWithNestedList(t *testing.T) {
	m := map[string]any{
		"items": []int64{1, 2, 3},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `items: [1, 2, 3]`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalMapWithNestedListMultiLine(t *testing.T) {
	m := map[string]any{
		"items": []string{"some long string 1", "some long string 2"},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `items: [
    | some long string 1
    | some long string 2
]`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalMapWithTypedMap(t *testing.T) {
	m := map[string]any{
		"typed": map[string]int64{
			"z": 1,
			"a": 2,
		},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `typed: {
    a: 2
    z: 1
}`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalMapWithTypedMapString(t *testing.T) {
	m := map[string]any{
		"typed": map[string]string{
			"key": "value",
		},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `typed: {
    key: | value
}`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalMapWithTypedMapDuration(t *testing.T) {
	m := map[string]any{
		"typed": map[string]time.Duration{
			"timeout": 30 * time.Minute,
		},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `typed: {
    timeout: 30m
}`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalMapWithTypedMapBool(t *testing.T) {
	m := map[string]any{
		"typed": map[string]bool{
			"enabled": true,
		},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `typed: {
    enabled: true
}`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalMapWithTypedMapUint64(t *testing.T) {
	m := map[string]any{
		"typed": map[string]uint64{
			"count": 42,
		},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `typed: {
    count: 0d42
}`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalMapWithTypedMapFloat64(t *testing.T) {
	m := map[string]any{
		"typed": map[string]float64{
			"pi": 3.14,
		},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `typed: {
    pi: 3.14
}`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalMapWithInt64List(t *testing.T) {
	m := map[string]any{
		"list": []int64{1, 2, 3},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `list: [1, 2, 3]`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalMapWithUint64List(t *testing.T) {
	m := map[string]any{
		"list": []uint64{1, 2, 3},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `list: [0d1, 0d2, 0d3]`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalMapWithFloat64List(t *testing.T) {
	m := map[string]any{
		"list": []float64{1.5, 2.5},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `list: [1.5, 2.5]`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalMapWithStringList(t *testing.T) {
	m := map[string]any{
		"list": []string{"a", "bb", "ccc"},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `list: ["a", "bb", "ccc"]`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalMapWithBoolList(t *testing.T) {
	m := map[string]any{
		"list": []bool{true, false},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `list: [true, false]`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalMapWithDurationList(t *testing.T) {
	m := map[string]any{
		"list": []time.Duration{1 * time.Second},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `list: [
    1s
]`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalMapWithEmptyStringList(t *testing.T) {
	m := map[string]any{
		"list": []string{},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `list: []`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalMapWithEmptyTypedMap(t *testing.T) {
	m := map[string]any{
		"empty": map[string]int64{},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `empty: {}`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalMapWithNestedEmptyMap(t *testing.T) {
	m := map[string]any{
		"outer": map[string]any{
			"empty": map[string]any{},
		},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `outer: {
    empty: {}
}`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalMapWithNestedEmptyList(t *testing.T) {
	m := map[string]any{
		"outer": map[string]any{
			"empty": []int64{},
		},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `outer: {
    empty: []
}`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalKeyWithUnderscore(t *testing.T) {
	m := map[string]any{
		"my_key": "value",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "my_key: | value"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalKeyWithDigits(t *testing.T) {
	m := map[string]any{
		"key123": "value",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "key123: | value"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalKeyWithSpace(t *testing.T) {
	m := map[string]any{
		"key with space": "value",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `"key with space": | value`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalKeyWithAsterisk(t *testing.T) {
	m := map[string]any{
		"key*": "value",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `"key*": | value`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalKeyWithHyphen(t *testing.T) {
	m := map[string]any{
		"my-key": "value",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `"my-key": | value`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalKeyWithUnicode(t *testing.T) {
	m := map[string]any{
		"key_ñ": "value",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `"key_ñ": | value`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalRawStringBlockSingleLine(t *testing.T) {
	m := map[string]any{
		"key": "single line\n",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `key: ~~~
    single line
    ~~~`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalRawStringBlockEmpty(t *testing.T) {
	m := map[string]any{
		"key": "\n",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `key: ~~~

    ~~~`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalRawStringBlockWithEmptyLines(t *testing.T) {
	m := map[string]any{
		"key": "line1\n\nline3\n",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `key: ~~~
    line1

    line3
    ~~~`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalIndentation(t *testing.T) {
	m := map[string]any{
		"level1": map[string]any{
			"level2": map[string]any{
				"level3": "value",
			},
		},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `level1: {
    level2: {
        level3: | value
    }
}`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalDurationZero(t *testing.T) {
	result, err := Marshal(time.Duration(0))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "0ns" {
		t.Errorf("expected 0ns, got %q", result)
	}
}

func TestMarshalDurationNanoseconds(t *testing.T) {
	result, err := Marshal(500 * time.Nanosecond)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "500ns" {
		t.Errorf("expected 500ns, got %q", result)
	}
}

func TestMarshalDurationMicroseconds(t *testing.T) {
	result, err := Marshal(500 * time.Microsecond)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "500us" {
		t.Errorf("expected 500us, got %q", result)
	}
}

func TestMarshalDurationMilliseconds(t *testing.T) {
	result, err := Marshal(500 * time.Millisecond)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "500ms" {
		t.Errorf("expected 500ms, got %q", result)
	}
}

func TestMarshalDurationHours(t *testing.T) {
	result, err := Marshal(2 * time.Hour)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "2h" {
		t.Errorf("expected 2h, got %q", result)
	}
}

func TestMarshalMapWithDurationValue(t *testing.T) {
	m := map[string]any{
		"timeout": 30 * time.Minute,
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "timeout: 30m"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalMapWithDurationListMultiple(t *testing.T) {
	m := map[string]any{
		"durations": []time.Duration{
			1 * time.Second,
			2 * time.Minute,
			3 * time.Hour,
		},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `durations: [
    1s
    2m
    3h
]`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalStringWithQuotes(t *testing.T) {
	s := `hello "world"`
	result, err := Marshal(s)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `| hello "world"`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalStringWithBackslash(t *testing.T) {
	s := `path\to\file`
	result, err := Marshal(s)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `| path\to\file`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalMapWithMixedSmallAndLargeStrings(t *testing.T) {
	m := map[string]any{
		"list": []string{"a", "bb", "ccc", "dddd", "eeeee", "f"},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// All are < 6 chars, so single line
	expected := `list: ["a", "bb", "ccc", "dddd", "eeeee", "f"]`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestMarshalMapWithMixedSmallAndLargeStrings2(t *testing.T) {
	m := map[string]any{
		"list": []string{"a", "bb", "ccc", "dddd", "eeeee", "ffffff"},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// "ffffff" has length 6, so multi-line
	expected := `list: [
    | a
    | bb
    | ccc
    | dddd
    | eeeee
    | ffffff
]`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalMapWithMapEntryOnOwnLine(t *testing.T) {
	m := map[string]any{
		"a-map": map[string]any{
			"k1": "v1",
		},
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `"a-map": {
    k1: | v1
}`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}

func TestMarshalMapWithMultipleEntries(t *testing.T) {
	m := map[string]any{
		"key1": "value1",
		"key2": "value2",
	}
	result, err := Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `key1: | value1
key2: | value2`
	if result != expected {
		t.Errorf("expected:\n%q\ngot:\n%q", expected, result)
	}
}
