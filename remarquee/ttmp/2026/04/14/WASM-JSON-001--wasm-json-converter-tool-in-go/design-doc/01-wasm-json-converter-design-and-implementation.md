# WASM JSON Converter - Design and Implementation

## Executive Summary

This document outlines the design and implementation plan for a Go-based JSON flattener tool that compiles to both native CLI binary and WebAssembly (WASM) for browser usage. The tool transforms nested JSON structures into flat key-value pairs using dot-notation keys, enabling easier data inspection, transformation, and integration with flat data formats (CSV, environment variables, etc.).

**Key deliverables:**
- Native CLI tool for command-line JSON processing
- Self-contained HTML page with embedded WASM module
- Shared core library used by both targets
- Comprehensive test suite

---

## Problem Statement

Working with deeply nested JSON structures can be cumbersome when:
- Inspecting large JSON payloads for specific values
- Transforming JSON to flat formats (CSV, key-value stores)
- Comparing JSON structures across versions
- Extracting values using simple path notation

Existing tools either require complex query syntax (jq) or don't provide a simple "flatten" operation. We want a lightweight tool that:
1. Runs from command line for shell scripting
2. Runs in browser for interactive usage without installation
3. Has zero runtime dependencies when deployed as WASM

---

## Current State

This is a greenfield project. No existing codebase or constraints.

**Starting point:**
- Empty directory at `/home/manuel/code/wesen/2026-04-14--wasm-transcript-conversation`
- Go 1.23+ available (based on system)
- Standard Go toolchain available

---

## Proposed Solution

### Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                      Shared Core Package                         │
│                    pkg/flatten/flatten.go                        │
│         ┌─────────────┐              ┌─────────────┐            │
│         │   CLI App   │              │  WASM App   │            │
│         │   main()    │              │   js.Global │            │
│         │  I/O, flags │              │   callbacks │            │
│         └──────┬──────┘              └──────┬──────┘            │
│                │                            │                    │
│                └────────────┬───────────────┘                    │
│                             │                                   │
│                    ┌────────▼────────┐                          │
│                    │ flatten.Flatten() │                          │
│                    │  (pure function)  │                          │
│                    └───────────────────┘                          │
└─────────────────────────────────────────────────────────────────┘
```

### Key Design Decisions

**1. JSON Flattener Algorithm**

We will implement a recursive depth-first traversal that:
- Converts nested objects to dot-notation keys (`{"a":{"b":1}}` → `{"a.b": 1}`)
- Converts arrays to index-notation keys (`{"a":[1,2]}` → `{"a.0": 1, "a.1": 2}`)
- Preserves primitive values (string, number, boolean, null)

**2. Target: Dual Compilation**

- **Native target:** `GOOS= GOARCH= go build` → binary for host OS
- **WASM target:** `GOOS=js GOARCH=wasm go build` → `.wasm` file

**3. WASM Bridge Design**

The WASM module exposes a single JavaScript-callable function:
```javascript
// JavaScript usage
const result = flattenJSON(inputJSON);
// Returns: JSON string of flattened object, or error message
```

Go's `syscall/js` package provides the bridge between Go functions and JavaScript.

---

## Detailed Design

### Package Structure

```
jsonflatten/
├── go.mod
├── Makefile                    # Build automation for CLI + WASM + HTML
├── README.md                   # Usage instructions
├── pkg/
│   └── flatten/
│       ├── flatten.go          # Core algorithm
│       └── flatten_test.go     # Comprehensive tests
├── cmd/
│   └── jsonflatten/
│       └── main.go             # CLI entry point
├── wasm/
│   └── main.go                 # WASM entry point
└── web/
    └── index.html              # Self-contained HTML page
```

### Core API Specification

```go
package flatten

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
}

// Flatten transforms a nested map into a flat map using dot notation.
// Returns error if input contains types that cannot be flattened.
func Flatten(input map[string]any, cfg *Config) (map[string]any, error)

// FlattenJSON takes raw JSON bytes and returns flattened JSON.
// This is the primary API for CLI and WASM usage.
func FlattenJSON(input []byte, cfg *Config) ([]byte, error)

// DefaultConfig returns a Config with default values.
func DefaultConfig() *Config
```

### CLI Design

```bash
# Basic usage
echo '{"user":{"name":"John","age":30}}' | jsonflatten
# Output: {"user.name":"John","user.age":30}

# From file
jsonflatten input.json

# With custom separator
jsonflatten --separator="_" input.json
# Output: {"user_name":"John","user_age":30}

# With prefix
jsonflatten --prefix="CONFIG" input.json
# Output: {"CONFIG.user.name":"John"}

# Pretty print
jsonflatten --pretty input.json
```

### WASM Bridge Implementation

```go
package main

import (
    "syscall/js"
    "github.com/user/jsonflatten/pkg/flatten"
)

func main() {
    // Register Go function as JavaScript global
    js.Global().Set("flattenJSON", js.FuncOf(flattenJSONWrapper))
    
    // Keep the program running (WASM requirement)
    select {}
}

func flattenJSONWrapper(this js.Value, args []js.Value) any {
    if len(args) < 1 {
        return js.ValueOf("error: missing input JSON")
    }
    
    input := args[0].String()
    result, err := flatten.FlattenJSON([]byte(input), flatten.DefaultConfig())
    if err != nil {
        return js.ValueOf("error: " + err.Error())
    }
    
    return js.ValueOf(string(result))
}
```

### HTML Page Design

The web interface provides:
1. Input textarea for JSON (with syntax highlighting optional)
2. "Flatten" button to trigger WASM conversion
3. Output textarea for flattened result
4. Error display area
5. Copy-to-clipboard functionality

The page embeds:
- The compiled `.wasm` file (base64-encoded or separate request)
- Go's `wasm_exec.js` runtime
- Custom UI logic

---

## Implementation Phases

### Phase 1: Core Library (30 min)
- [ ] Initialize Go module
- [ ] Implement `pkg/flatten/flatten.go` with recursive algorithm
- [ ] Write comprehensive unit tests
- [ ] Validate with sample JSON inputs

### Phase 2: CLI Tool (20 min)
- [ ] Create `cmd/jsonflatten/main.go`
- [ ] Add flag parsing (separator, prefix, pretty)
- [ ] Implement stdin/file reading
- [ ] Test with various JSON files

### Phase 3: WASM Target (30 min)
- [ ] Create `wasm/main.go` with syscall/js bindings
- [ ] Implement `flattenJSON()` JavaScript-exposed function
- [ ] Test WASM compilation
- [ ] Create `web/index.html` interface

### Phase 4: Build Automation (20 min)
- [ ] Create Makefile with targets:
  - `make build` (CLI binary)
  - `make wasm` (WASM module)
  - `make web` (self-contained HTML)
  - `make test` (run all tests)
- [ ] Ensure reproducible builds

### Phase 5: Documentation (20 min)
- [ ] Write README with installation and usage
- [ ] Document WASM embedding approach
- [ ] Add example JSON files
- [ ] Update this design document with any changes

---

## Testing Strategy

### Unit Tests (pkg/flatten)

Test cases covering:
1. **Basic objects:** Single-level maps
2. **Nested objects:** 2-3 levels deep
3. **Arrays:** Mixed with objects
4. **Edge cases:** Empty objects, null values, deeply nested structures
5. **Error cases:** Invalid JSON input, circular references (if applicable)

### Integration Tests (CLI)

1. **Stdin pipeline:** `cat file.json | jsonflatten`
2. **File input:** `jsonflatten file.json`
3. **Flag combinations:** separator, prefix, pretty print

### Browser Tests (WASM)

1. **Manual testing:** Open HTML page, paste JSON, verify output
2. **Edge cases:** Large payloads, malformed JSON, Unicode content

---

## Risks and Mitigations

| Risk | Likelihood | Impact | Mitigation |
|------|-----------|--------|------------|
| WASM file size too large | Medium | High | Use `wasm-opt` (Binaryen) for optimization; consider lazy loading |
| Go WASM runtime compatibility | Low | High | Target modern browsers; test on Chrome/Firefox/Safari |
| JSON parsing performance on large files | Medium | Medium | Add streaming support later; document size limits |
| Array index notation confusion | Low | Low | Document behavior clearly; consider optional bracket notation |

---

## Alternatives Considered

| Approach | Pros | Cons | Decision |
|----------|------|------|----------|
| **Go with WASM** (selected) | Single codebase, type safety, fast WASM | Slightly larger WASM output | Selected for maintainability |
| Pure JavaScript | Smaller bundle, no build step | Duplicate logic, no CLI | Rejected: want shared code |
| Rust + WASM | Smaller WASM output | Steeper learning curve, more complexity | Rejected: Go is simpler for this use case |
| TinyGo | Smaller WASM output | Limited stdlib support | Deferred: can migrate later if size matters |

---

## Open Questions

1. **Separator customization:** Should we support array bracket notation (`items[0]`) in addition to dot notation (`items.0`)?
2. **Output format:** Should we support reverse operation (unflatten) for round-trip testing?
3. **WASM embedding:** Should the HTML embed the WASM as base64 data URI or fetch it separately?

---

## References

### Files (to be created)

| File | Purpose |
|------|---------|
| `go.mod` | Go module definition |
| `pkg/flatten/flatten.go` | Core flattening algorithm |
| `pkg/flatten/flatten_test.go` | Unit tests |
| `cmd/jsonflatten/main.go` | CLI entry point |
| `wasm/main.go` | WASM entry point |
| `web/index.html` | Browser interface |
| `Makefile` | Build automation |

### External References

- [Go WebAssembly Wiki](https://github.com/golang/go/wiki/WebAssembly)
- `syscall/js` package documentation
- TinyGo WASM optimization (future consideration)

---

## Changelog

| Date | Entry | Related Files |
|------|-------|---------------|
| 2026-04-15 | Initial design document created | This file |
