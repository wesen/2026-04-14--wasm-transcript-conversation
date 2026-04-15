// Package flatten provides JSON flattening functionality.
// It transforms nested JSON structures into flat key-value pairs
// using dot-notation keys.
package flatten

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

// Config holds flattening options.
type Config struct {
	// Separator is the delimiter between path components.
	// Default: "."
	Separator string

	// Prefix is prepended to all keys.
	// Default: ""
	Prefix string

	// MaxDepth limits recursion depth (0 = unlimited).
	// Default: 0
	MaxDepth int

	// UseBracketsForArrays uses bracket notation for array indices
	// instead of dot notation (e.g., "items[0]" vs "items.0").
	// Default: false
	UseBracketsForArrays bool
}

// DefaultConfig returns a Config with default values.
func DefaultConfig() *Config {
	return &Config{
		Separator:            ".",
		Prefix:               "",
		MaxDepth:             0,
		UseBracketsForArrays: false,
	}
}

// Flatten transforms a nested map into a flat map using dot notation.
// It recursively traverses the input and produces flattened key-value pairs.
func Flatten(input map[string]any, cfg *Config) (map[string]any, error) {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	result := make(map[string]any)

	for key, value := range input {
		fullKey := key
		if cfg.Prefix != "" {
			fullKey = cfg.Prefix + cfg.Separator + key
		}

		if err := flattenValue(fullKey, value, result, cfg, 1); err != nil {
			return nil, err
		}
	}

	return result, nil
}

// flattenValue recursively flattens a value into the result map.
func flattenValue(key string, value any, result map[string]any, cfg *Config, depth int) error {
	// Check depth limit (stop when we reach max depth)
	if cfg.MaxDepth > 0 && depth >= cfg.MaxDepth {
		result[key] = value
		return nil
	}

	switch v := value.(type) {
	case map[string]any:
		// Recursively flatten nested objects
		for nestedKey, nestedValue := range v {
			newKey := key + cfg.Separator + nestedKey
			if err := flattenValue(newKey, nestedValue, result, cfg, depth+1); err != nil {
				return err
			}
		}

	case []any:
		// Flatten arrays with index notation
		for i, item := range v {
			var indexKey string
			if cfg.UseBracketsForArrays {
				indexKey = fmt.Sprintf("%s[%d]", key, i)
			} else {
				indexKey = key + cfg.Separator + strconv.Itoa(i)
			}
			if err := flattenValue(indexKey, item, result, cfg, depth+1); err != nil {
				return err
			}
		}

	case nil, string, float64, bool:
		// Primitive types - store directly
		result[key] = v

	case json.Number:
		// Preserve JSON numbers as-is
		result[key] = v

	case int:
		result[key] = float64(v)
	case int64:
		result[key] = float64(v)
	case float32:
		result[key] = float64(v)

	default:
		// For any other type, convert to string
		result[key] = fmt.Sprintf("%v", v)
	}

	return nil
}

// FlattenJSON takes raw JSON bytes and returns flattened JSON.
// This is the primary API for CLI and WASM usage.
func FlattenJSON(input []byte, cfg *Config) ([]byte, error) {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	// Parse JSON
	var data map[string]any
	decoder := json.NewDecoder(bytes.NewReader(input))
	decoder.UseNumber() // Preserve numbers as json.Number

	if err := decoder.Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Flatten
	flat, err := Flatten(data, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to flatten: %w", err)
	}

	// Serialize back to JSON
	output, err := json.Marshal(flat)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal result: %w", err)
	}

	return output, nil
}

// FlattenJSONPretty takes raw JSON bytes and returns indented flattened JSON.
func FlattenJSONPretty(input []byte, cfg *Config) ([]byte, error) {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	// Parse JSON
	var data map[string]any
	decoder := json.NewDecoder(bytes.NewReader(input))
	decoder.UseNumber()

	if err := decoder.Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Flatten
	flat, err := Flatten(data, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to flatten: %w", err)
	}

	// Serialize with indentation
	output, err := json.MarshalIndent(flat, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal result: %w", err)
	}

	return output, nil
}
