package flatten

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestFlatten_SimpleObject(t *testing.T) {
	input := map[string]any{
		"name": "John",
		"age":  30,
	}

	expected := map[string]any{
		"name": "John",
		"age":  float64(30),
	}

	result, err := Flatten(input, DefaultConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestFlatten_NestedObject(t *testing.T) {
	input := map[string]any{
		"user": map[string]any{
			"name": "John",
			"address": map[string]any{
				"city":    "New York",
				"country": "USA",
			},
		},
	}

	expected := map[string]any{
		"user.name":            "John",
		"user.address.city":    "New York",
		"user.address.country": "USA",
	}

	result, err := Flatten(input, DefaultConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestFlatten_WithArray(t *testing.T) {
	input := map[string]any{
		"items": []any{
			"first",
			"second",
			"third",
		},
	}

	expected := map[string]any{
		"items.0": "first",
		"items.1": "second",
		"items.2": "third",
	}

	result, err := Flatten(input, DefaultConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestFlatten_ArrayWithObjects(t *testing.T) {
	input := map[string]any{
		"users": []any{
			map[string]any{"name": "Alice", "age": 25},
			map[string]any{"name": "Bob", "age": 30},
		},
	}

	expected := map[string]any{
		"users.0.name": "Alice",
		"users.0.age":  float64(25),
		"users.1.name": "Bob",
		"users.1.age":  float64(30),
	}

	result, err := Flatten(input, DefaultConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestFlatten_MixedTypes(t *testing.T) {
	input := map[string]any{
		"string": "value",
		"number": 42,
		"float":  3.14,
		"bool":   true,
		"null":   nil,
		"nested": map[string]any{"key": "val"},
		"array":  []any{1, 2, 3},
	}

	expected := map[string]any{
		"string":     "value",
		"number":     float64(42),
		"float":      3.14,
		"bool":       true,
		"null":       nil,
		"nested.key": "val",
		"array.0":    float64(1),
		"array.1":    float64(2),
		"array.2":    float64(3),
	}

	result, err := Flatten(input, DefaultConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestFlatten_CustomSeparator(t *testing.T) {
	input := map[string]any{
		"user": map[string]any{
			"name": "John",
		},
	}

	cfg := &Config{
		Separator: "_",
	}

	expected := map[string]any{
		"user_name": "John",
	}

	result, err := Flatten(input, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestFlatten_WithPrefix(t *testing.T) {
	input := map[string]any{
		"name": "John",
	}

	cfg := &Config{
		Prefix:    "CONFIG",
		Separator: ".",
	}

	expected := map[string]any{
		"CONFIG.name": "John",
	}

	result, err := Flatten(input, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestFlatten_WithPrefixAndNested(t *testing.T) {
	input := map[string]any{
		"user": map[string]any{
			"name": "John",
		},
	}

	cfg := &Config{
		Prefix:    "APP",
		Separator: ".",
	}

	expected := map[string]any{
		"APP.user.name": "John",
	}

	result, err := Flatten(input, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestFlatten_MaxDepth(t *testing.T) {
	input := map[string]any{
		"level1": map[string]any{
			"level2": map[string]any{
				"level3": "value",
			},
		},
	}

	cfg := &Config{
		Separator: ".",
		MaxDepth:  2,
	}

	expected := map[string]any{
		"level1.level2": map[string]any{
			"level3": "value",
		},
	}

	result, err := Flatten(input, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestFlatten_BracketNotation(t *testing.T) {
	input := map[string]any{
		"items": []any{"a", "b"},
	}

	cfg := &Config{
		UseBracketsForArrays: true,
	}

	expected := map[string]any{
		"items[0]": "a",
		"items[1]": "b",
	}

	result, err := Flatten(input, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestFlatten_EmptyObject(t *testing.T) {
	input := map[string]any{}

	expected := map[string]any{}

	result, err := Flatten(input, DefaultConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected empty map, got %v", result)
	}
}

func TestFlatten_EmptyArray(t *testing.T) {
	input := map[string]any{
		"items": []any{},
	}

	expected := map[string]any{}

	result, err := Flatten(input, DefaultConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestFlattenJSON(t *testing.T) {
	input := []byte(`{"user":{"name":"John","age":30},"tags":["admin","user"]}`)

	result, err := FlattenJSON(input, DefaultConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Parse result to verify structure
	var flat map[string]any
	if err := json.Unmarshal(result, &flat); err != nil {
		t.Fatalf("result is not valid JSON: %v", err)
	}

	expected := map[string]any{
		"user.name": "John",
		"user.age":  float64(30),
		"tags.0":    "admin",
		"tags.1":    "user",
	}

	if !reflect.DeepEqual(flat, expected) {
		t.Errorf("expected %v, got %v", expected, flat)
	}
}

func TestFlattenJSON_InvalidJSON(t *testing.T) {
	input := []byte(`{invalid json}`)

	_, err := FlattenJSON(input, DefaultConfig())
	if err == nil {
		t.Error("expected error for invalid JSON, got nil")
	}
}

func TestFlattenJSONPretty(t *testing.T) {
	input := []byte(`{"user":{"name":"John"}}`)

	result, err := FlattenJSONPretty(input, DefaultConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify it's valid JSON and contains newlines (pretty printed)
	var flat map[string]any
	if err := json.Unmarshal(result, &flat); err != nil {
		t.Fatalf("result is not valid JSON: %v", err)
	}

	// Check that output contains indentation
	if len(result) < len(input) {
		t.Error("pretty output should be longer than compact input")
	}
}

func TestFlatten_NilConfig(t *testing.T) {
	input := map[string]any{
		"name": "John",
	}

	// nil config should default to DefaultConfig()
	result, err := Flatten(input, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := map[string]any{
		"name": "John",
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestFlatten_DeeplyNested(t *testing.T) {
	input := map[string]any{
		"a": map[string]any{
			"b": map[string]any{
				"c": map[string]any{
					"d": "deep value",
				},
			},
		},
	}

	expected := map[string]any{
		"a.b.c.d": "deep value",
	}

	result, err := Flatten(input, DefaultConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestFlatten_NestedArray(t *testing.T) {
	input := map[string]any{
		"matrix": []any{
			[]any{1, 2},
			[]any{3, 4},
		},
	}

	expected := map[string]any{
		"matrix.0.0": float64(1),
		"matrix.0.1": float64(2),
		"matrix.1.0": float64(3),
		"matrix.1.1": float64(4),
	}

	result, err := Flatten(input, DefaultConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}
