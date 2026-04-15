//go:build js && wasm
// +build js,wasm

// WASM entry point for jsonflatten.
// This package exposes Go functions to JavaScript for browser-based JSON flattening.
package main

import (
	"syscall/js"

	"jsonflatten/pkg/flatten"
)

func main() {
	// Register the flattenJSON function in the JavaScript global scope
	js.Global().Set("flattenJSON", js.FuncOf(flattenJSONWrapper))
	js.Global().Set("flattenJSONPretty", js.FuncOf(flattenJSONPrettyWrapper))

	// Keep the program running (required for WASM)
	// The WASM module must not exit or the exported functions become unavailable
	select {}
}

// flattenJSONWrapper is the JavaScript-callable wrapper.
// It accepts a JSON string and returns the flattened JSON string.
// Signature in JavaScript: flattenJSON(inputJSON) -> string
func flattenJSONWrapper(this js.Value, args []js.Value) any {
	if len(args) < 1 {
		return js.ValueOf(`{"error":"missing input: expected JSON string"}`)
	}

	// Get the input JSON string from JavaScript
	input := args[0].String()

	// Use default configuration
	cfg := flatten.DefaultConfig()

	// Flatten the JSON
	result, err := flatten.FlattenJSON([]byte(input), cfg)
	if err != nil {
		// Return error as JSON string
		errorJSON := `{"error":"` + err.Error() + `"}`
		return js.ValueOf(errorJSON)
	}

	// Return the flattened JSON as a JavaScript string
	return js.ValueOf(string(result))
}

// flattenJSONPrettyWrapper returns pretty-printed flattened JSON.
// Signature: flattenJSONPretty(inputJSON) -> string
func flattenJSONPrettyWrapper(this js.Value, args []js.Value) any {
	if len(args) < 1 {
		return js.ValueOf(`{"error":"missing input: expected JSON string"}`)
	}

	input := args[0].String()
	cfg := flatten.DefaultConfig()

	result, err := flatten.FlattenJSONPretty([]byte(input), cfg)
	if err != nil {
		errorJSON := `{"error":"` + err.Error() + `"}`
		return js.ValueOf(errorJSON)
	}

	return js.ValueOf(string(result))
}
