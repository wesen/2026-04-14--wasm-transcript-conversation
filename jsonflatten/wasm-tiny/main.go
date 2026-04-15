//go:build tinygo

// TinyGo WASM entry point for jsonflatten.
// Uses //go:export for JavaScript interop (different from standard Go's syscall/js).
// Build with: tinygo build -o jsonflatten-tiny.wasm -target wasm-unknown -gc=leaking -no-debug ./wasm-tiny/
package main

import (
	"unsafe"

	"jsonflatten/pkg/flatten"
)

// Global buffer for output to avoid allocation on each call
var outputBuffer [65536]byte

// flattenJSON exports the flatten function to JavaScript.
// This function takes a pointer to input JSON in WASM memory and returns a pointer to output.
//go:export flattenJSON
func flattenJSON(inputPtr *byte, inputLen int32) *byte {
	// Read input from WASM memory
	input := make([]byte, inputLen)
	for i := int32(0); i < inputLen; i++ {
		input[i] = *(*byte)(addUnsafe(inputPtr, i))
	}

	// Process
	cfg := flatten.DefaultConfig()
	result, err := flatten.FlattenJSON(input, cfg)

	var output []byte
	if err != nil {
		output = []byte(`{"error":"` + err.Error() + `"}`)
	} else {
		output = result
	}

	// Copy to global buffer (ensure null termination for C compatibility)
	outputLen := len(output)
	if outputLen > len(outputBuffer)-1 {
		outputLen = len(outputBuffer) - 1
	}
	for i := 0; i < outputLen; i++ {
		outputBuffer[i] = output[i]
	}
	outputBuffer[outputLen] = 0

	return &outputBuffer[0]
}

// getOutputBuffer returns the pointer to the global output buffer.
// Useful for JavaScript to know where to read from.
//go:export getOutputBuffer
func getOutputBuffer() *byte {
	return &outputBuffer[0]
}

// Helper for pointer arithmetic
func addUnsafe(ptr *byte, offset int32) *byte {
	return (*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(ptr)) + uintptr(offset)))
}

func main() {
	// TinyGo WASM requires a main function but it can be empty
	// for library-style WASM modules. The exported functions are
	// available immediately after instantiation.
}
