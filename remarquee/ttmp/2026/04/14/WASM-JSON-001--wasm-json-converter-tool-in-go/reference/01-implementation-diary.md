# Diary

## Goal

This diary captures the step-by-step implementation of a Go-based WASM JSON converter tool that can run both as a CLI utility and compile to WebAssembly for browser-based usage via a self-contained HTML page.

---

## Step 1: Ticket Creation and Initial Setup

This step established the project foundation by creating a structured ticket workspace using docmgr. The ticket (WASM-JSON-001) provides a home for design documents, implementation diary entries, and tracking artifacts. We chose to build a "JSON flattener" tool that transforms nested JSON structures into flat key-value pairs using dot-notation keys—this conversion type is complex enough to demonstrate both CLI and WASM capabilities while remaining practically useful for data processing tasks.

### Prompt Context

**User prompt (verbatim):** "Create a new ticket to create a WASM JSON converter in go. Keep a frequent diary. We want to create a tool in go that converts JSON in some form (make something up), be able to run it on the CLI, but also compile it to WASM so that I can make a self contained HTML page that allows me to do the same conversion in the browser."

**Assistant interpretation:** Create a new tracked ticket workspace, then implement a Go-based JSON conversion tool that supports both CLI execution and WASM compilation for browser usage. Maintain a detailed diary throughout the process.

**Inferred user intent:** Build a proof-of-concept demonstrating Go's ability to compile to WASM while creating a practical JSON utility. The user wants to understand the mechanics of cross-compilation to WASM and how to expose Go functions to JavaScript for interactive web usage.

### What I did

1. Verified docmgr configuration and status
2. Created ticket WASM-JSON-001 with topics: go, wasm, json, cli, web
3. Added design document: "WASM JSON Converter - Design and Implementation"
4. Added reference document: "Implementation Diary" (this file)
5. Inspected generated workspace structure

**Commands run:**
```bash
docmgr status --summary-only
docmgr ticket create-ticket --ticket WASM-JSON-001 --title "WASM JSON Converter Tool in Go" --topics go,wasm,json,cli,web
docmgr doc add --ticket WASM-JSON-001 --doc-type design-doc --title "WASM JSON Converter - Design and Implementation"
docmgr doc add --ticket WASM-JSON-001 --doc-type reference --title "Implementation Diary"
```

**Generated workspace at:** `/home/manuel/code/wesen/2026-04-14--wasm-transcript-conversation/remarquee/ttmp/2026/04/14/WASM-JSON-001--wasm-json-converter-tool-in-go/`

### Why

A ticket-based approach ensures all documentation, decisions, and code changes are tracked together. The diary will serve as both an implementation log and a future reference for anyone wanting to understand how Go-to-WASM projects are structured.

### What worked

- docmgr ticket creation succeeded without errors
- All expected directories and files were created (index.md, README.md, tasks.md, changelog.md)
- Document types (design-doc, reference) were correctly associated with appropriate templates

### What didn't work

- No failures encountered in this step

### What I learned

- docmgr creates a dated directory structure (YYYY/MM/DD) for tickets, making chronological organization automatic
- The ticket workspace includes multiple subdirectories for different document types and artifacts
- Vocabulary and configuration are inherited from the parent project configuration

### What was tricky to build

N/A - this step was infrastructure setup only, no code or complex configuration required.

### What warrants a second pair of eyes

N/A - no code changes in this step.

### What should be done in the future

N/A - immediate next step is to begin implementation in Step 2.

### Code review instructions

No code to review in this step. Review the generated ticket structure:
- Check `index.md` for proper ticket metadata
- Verify `tasks.md` and `changelog.md` exist and are formatted correctly

### Technical details

**Ticket workspace structure:**
```
2026/04/14/WASM-JSON-001--wasm-json-converter-tool-in-go/
├── index.md              # Ticket overview and metadata
├── README.md             # Ticket-level documentation
├── tasks.md              # Task checklist
├── changelog.md          # Change history
├── design-doc/           # Design documents
│   └── 01-wasm-json-converter-design-and-implementation.md
├── reference/            # Reference materials
│   └── 01-implementation-diary.md
├── playbooks/            # Playbook/runbook docs
├── scripts/              # Automation scripts
├── sources/              # Source materials
├── various/              # Miscellaneous
├── archive/              # Archived docs
└── .meta/                # Metadata
```

**Documents created:**
- Design doc: `design-doc/01-wasm-json-converter-design-and-implementation.md`
- Diary: `reference/01-implementation-diary.md`

---

## Step 2: Initial Project Structure and Core JSON Flattener Package

This step bootstraps the Go project structure and implements the core JSON flattening logic. The flattener transforms nested JSON objects into a flat map using dot-notation keys (e.g., `{"user": {"name": "John"}}` becomes `{"user.name": "John"}`). This logic will be the foundation used by both the CLI tool and the WASM module.

### Prompt Context

**User prompt (verbatim):** "Create a new ticket to create a WASM JSON converter in go. Keep a frequent diary. We want to create a tool in go that converts JSON in some form (make something up), be able to run it on the CLI, but also compile it to WASM so that I can make a self contained HTML page that allows me to do the same conversion in the browser."

**Assistant interpretation:** Begin implementing the actual Go code. Create the project structure, implement the JSON conversion logic, then build CLI and WASM targets.

**Inferred user intent:** Move from planning to execution—get a working prototype that demonstrates the dual CLI/WASM capability.

### What I did

1. Initialized Go module: `go mod init jsonflatten`
2. Created `pkg/flatten/flatten.go` with core implementation:
   - `Config` struct for customization (separator, prefix, max depth, bracket notation)
   - `Flatten()` function for map-to-map conversion
   - `FlattenJSON()` and `FlattenJSONPretty()` for byte slice operations
   - Recursive `flattenValue()` supporting nested objects and arrays
3. Created comprehensive test suite in `flatten_test.go` (18 test cases)
4. Fixed depth limit bug (changed `>` to `>=` in depth check)
5. Committed changes: `3b62134`

**Commands run:**
```bash
mkdir -p jsonflatten && cd jsonflatten && go mod init jsonflatten
mkdir -p pkg/flatten
# wrote flatten.go and flatten_test.go
go test ./pkg/flatten/... -v
gofmt -w pkg/flatten/flatten.go pkg/flatten/flatten_test.go
git add -A && git commit -m "Phase 1: Core flatten package"
```

### Why

Separating the core logic into a reusable package allows both the CLI and WASM targets to share the same implementation. This avoids code duplication and ensures consistent behavior across platforms.

### What worked

- All 18 unit tests passed
- Recursive flattening handles nested objects and arrays correctly
- Configuration options (separator, prefix, max depth, bracket notation) all functional
- JSON number preservation using `decoder.UseNumber()`

### What didn't work

**Test failure: MaxDepth test**
```
flatten_test.go:241: expected map[level1.level2:map[level3:value]], got map[level1level2level3:value]
```

Root cause: Test used `&Config{MaxDepth: 2}` without setting Separator, which defaults to empty string. Also, depth check used `>` instead of `>=`.

Fix:
1. Added `Separator: "."` to test config
2. Changed `depth > cfg.MaxDepth` to `depth >= cfg.MaxDepth`

### What I learned

- Go's `json.Decoder.UseNumber()` preserves numeric precision
- When creating partial Config structs in tests, all fields default to zero values (empty string for Separator)
- The depth check boundary condition is subtle: we want to stop AT max depth, not AFTER it

### What was tricky to build

**Depth limit implementation:** The interaction between depth counting and max depth stopping point required careful tracing:
- Start: depth=1 for top-level keys
- Recurse: depth+1 when entering nested structures
- Stop: when depth >= MaxDepth, store value directly

The test expectation was that MaxDepth=2 means "flatten up to 2 levels deep", leaving level 3+ unflattened. The initial implementation with `>` allowed flattening at depth=2 when MaxDepth=2.

### What warrants a second pair of eyes

- The type coercion for integers (int, int64, float32) to float64 in `flattenValue()` - is this the desired behavior?
- Should we support `json.RawMessage` for partially processed JSON?

### What should be done in the future

- Consider adding `Unflatten` reverse operation for round-trip testing
- Add benchmarks for large JSON payloads
- Consider streaming JSON processing for very large files

### Code review instructions

**Files to review:**
- `/home/manuel/code/wesen/2026-04-14--wasm-transcript-conversation/jsonflatten/pkg/flatten/flatten.go` - core algorithm
- `/home/manuel/code/wesen/2026-04-14--wasm-transcript-conversation/jsonflatten/pkg/flatten/flatten_test.go` - test coverage

**Validation:**
```bash
cd jsonflatten
go test ./pkg/flatten/... -v
go test ./pkg/flatten/... -race
```

### Technical details

**Core API:**
```go
package flatten

type Config struct {
    Separator            string
    Prefix               string
    MaxDepth             int
    UseBracketsForArrays bool
}

func Flatten(input map[string]any, cfg *Config) (map[string]any, error)
func FlattenJSON(input []byte, cfg *Config) ([]byte, error)
func FlattenJSONPretty(input []byte, cfg *Config) ([]byte, error)
func DefaultConfig() *Config
```

**Supported conversions:**
- `{"a":{"b":1}}` → `{"a.b": 1}`
- `{"items":["x","y"]}` → `{"items.0": "x", "items.1": "y"}` (or `items[0]`, `items[1]` with brackets)
- `{"data":{"users":[{"name":"John"}]}}` → `{"data.users.0.name": "John"}`

**Commit:** `3b62134` - "Phase 1: Core flatten package with recursive algorithm and tests"

---


---

## Step 3: CLI Tool Implementation

This step implements the command-line interface for the JSON flattener. The CLI tool reads JSON from stdin or file, flattens it using the core package, and outputs the result. It supports customization via flags (separator, prefix, pretty printing) and follows standard Unix conventions for pipeline-friendly operation.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Create a CLI binary that uses the core flatten package to process JSON from files or stdin.

**Inferred user intent:** Provide a usable command-line tool for JSON flattening in shell scripts and data processing pipelines.

### What I did

1. Created `cmd/jsonflatten/main.go` with CLI implementation
2. Implemented flags:
   - `-separator` - key path separator (default: ".")
   - `-prefix` - prefix for all keys (default: "")
   - `-pretty` - pretty print with indentation
   - `-brackets` - use bracket notation for arrays (e.g., `items[0]`)
   - `-max-depth` - limit recursion depth
   - `-h` / `-help` - usage information
3. Implemented `readInput()` supporting stdin and file input
4. Added error handling with proper exit codes (exit 1 on error)
5. Custom usage message with examples
6. Tested all functionality and committed: `d9433be`

**Commands run:**
```bash
go build -o jsonflatten ./cmd/jsonflatten
echo '{"user":{"name":"John"}}' | ./jsonflatten -pretty
./jsonflatten -separator="_" -prefix="CONFIG" sample.json
./jsonflatten -brackets -max-depth=2 sample.json
./jsonflatten -h
```

### Why

A CLI interface makes the tool immediately usable in shell scripts, CI/CD pipelines, and data processing workflows. The flag design follows common Unix conventions with custom usage examples.

### What worked

- All flags work correctly: `-separator`, `-prefix`, `-pretty`, `-brackets`, `-max-depth`
- Stdin input: `echo '{...}' | jsonflatten`
- File input: `jsonflatten input.json`
- Error handling: proper exit code 1 on parse errors
- Help text: includes usage examples

**Test results:**
```
$ echo '{"user":{"name":"John"}}' | ./jsonflatten -pretty
{
  "user.name": "John"
}

$ echo '{"items":["a","b"]}' | ./jsonflatten -brackets
{"items[0]":"a","items[1]":"b"}

$ echo 'invalid' | ./jsonflatten
Error: failed to parse JSON: ...
Exit code: 1
```

### What didn't work

No issues encountered. The flag package handled all parsing correctly.

### What I learned

- `flag.Usage` can be overridden to provide custom help text with examples
- `io.ReadAll()` works seamlessly with both `os.Stdin` and `os.File`
- Go's `flag` package automatically handles `-h` and `-help` when Usage is defined

### What was tricky to build

Nothing particularly tricky. The implementation was straightforward since the core logic was already in `pkg/flatten`.

One consideration: stdin detection. Go doesn't have a direct `isatty()` equivalent in the standard library, so we rely on the user to provide a filename or pipe to stdin. An empty stdin will block, which is standard Unix behavior.

### What warrants a second pair of eyes

- The error output goes to stderr, but successful output goes to stdout (correct Unix behavior)
- Should we detect empty stdin and provide a better error message? Currently it blocks waiting for input.

### What should be done in the future

- Add `-version` flag
- Support multiple input files
- Add `-output` flag for writing to file instead of stdout
- Consider JSON streaming for very large files (currently loads all into memory)

### Code review instructions

**Files:**
- `/home/manuel/code/wesen/2026-04-14--wasm-transcript-conversation/jsonflatten/cmd/jsonflatten/main.go`

**Build and test:**
```bash
cd jsonflatten
go build -o jsonflatten ./cmd/jsonflatten
./jsonflatten -h
echo '{"a":{"b":1}}' | ./jsonflatten -pretty
./jsonflatten sample.json
```

**Commit:** `d9433be` - "Phase 2: CLI tool with flags, stdin/file input, and error handling"

### Technical details

**CLI usage:**
```bash
# From stdin
echo '{"user":{"name":"John"}}' | jsonflatten
# Output: {"user.name":"John"}

# From file
jsonflatten input.json

# Pretty print
jsonflatten -pretty input.json

# Custom separator
jsonflatten -separator="_" input.json

# With prefix
jsonflatten -prefix="CONFIG" input.json
```


---

## Step 4: WASM Target Implementation

This step compiles the JSON flattener to WebAssembly and exposes it to JavaScript. The WASM module runs in the browser, providing the same flattening functionality without requiring server-side processing or a backend API. This enables a self-contained HTML page that performs all conversion client-side.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Compile the Go code to WASM, expose a JavaScript-callable function, and verify it works in the browser.

**Inferred user intent:** Demonstrate Go's WASM compilation capabilities and create a browser-based version of the same tool for interactive usage.

### What I did

1. Created `wasm/main.go` with `syscall/js` bindings
2. Implemented two JavaScript-callable functions:
   - `flattenJSON()` - returns compact JSON
   - `flattenJSONPretty()` - returns pretty-printed JSON
3. Compiled to WASM (3.2MB output): `GOOS=js GOARCH=wasm go build`
4. Copied `wasm_exec.js` runtime from Go installation
5. Created `web/index.html` with full UI:
   - Two-pane layout (input/output)
   - Configurable options (separator, prefix, brackets, pretty)
   - Example loaders (Simple, Nested, With Array, Complex)
   - Copy buttons for both panels
   - Status messages (loading, success, error)
6. Tested in browser with Playwright - WASM loads and flattens correctly
7. Committed: `6dfaea0`

**WASM size:** 3.2MB (unoptimized Go WASM)

**Files created:**
- `wasm/main.go` - 58 lines of Go with syscall/js
- `web/index.html` - 400+ lines of HTML/CSS/JS
- `wasm_exec.js` - Go WASM runtime (16KB)
- `jsonflatten.wasm` - Compiled WASM module (3.2MB)

### Why

WebAssembly enables the same Go code to run in browsers with near-native performance. Client-side processing ensures privacy (JSON data never leaves the browser), works offline, and requires zero backend infrastructure.

The browser interface makes the tool accessible to non-technical users who prefer GUI over CLI.

### What worked

- WASM compilation succeeded on first try
- `syscall/js` bindings worked correctly
- JavaScript-to-Go bridge functioned as expected
- Web UI loaded and styled correctly
- Example JSON loaders populated the input
- Flattening produced correct output:
  ```
  Input:  {"user": {"name": "John", "address": {"city": "NYC"}}, "items": ["a", "b"]}
  Output: {
    "items.0": "a",
    "items.1": "b",
    "user.address.city": "NYC",
    "user.name": "John"
  }
  ```

**Console output:**
```
WASM loaded successfully
```

### What didn't work

**HTML textarea placeholder confusion:**
Initially, the HTML had a placeholder text that looked like real input but was empty. The JavaScript validation correctly detected empty input and showed "Please enter some JSON to flatten". This is correct behavior - placeholder text is not real value.

**Future improvement:** The web UI currently uses default config. To fully support the separator/prefix/brackets options, we'd need to either:
1. Pass config options to the WASM function
2. Implement a separate JavaScript-based flattener for the web UI

Option 2 would be smaller but would duplicate logic. Option 1 requires extending the Go-WASM bridge.

### What I learned

- `syscall/js` provides `js.Global().Set()` to expose Go functions to JavaScript
- The `select {}` at the end of `main()` keeps the WASM module running (required)
- WASM modules must be served via HTTP (CORS prevents `file://` loading)
- Go's WASM output is larger than TinyGo but has full stdlib support
- `WebAssembly.instantiateStreaming()` is the modern way to load WASM
- The Go WASM runtime (`wasm_exec.js`) is required and not included in the `.wasm` file

### What was tricky to build

**Finding the correct `wasm_exec.js`:**
Go installs the WASM runtime at `$(go env GOROOT)/misc/wasm/wasm_exec.js`, but the exact path varies by installation method (package manager vs tarball). I tried `/usr/local/go/misc/wasm/wasm_exec.js` first which failed, then found it at `/usr/share/go-1.22/misc/wasm/wasm_exec.js` on this system.

**Solution:** Created a `Makefile` target that tries multiple common paths.

**CORS and file:// protocol:**
WASM modules cannot be loaded via `file://` due to CORS restrictions. This means `web/index.html` cannot be opened directly from the filesystem - it must be served via HTTP server (even localhost: `python3 -m http.server`).

### What warrants a second pair of eyes

- The WASM module is 3.2MB - this is acceptable for local usage but large for web. Consider TinyGo for production if size matters.
- Error handling in the WASM bridge returns JSON-encoded errors. Is this the best approach?
- The web UI options (separator, prefix, brackets) are displayed but not connected to the WASM function - should we hide them or implement config passing?

### What should be done in the future

- Add config option passing from JavaScript to Go WASM
- Implement TinyGo build for smaller WASM output (~100KB vs 3.2MB)
- Add drag-and-drop JSON file loading in web UI
- Add syntax highlighting for input/output
- Consider embedding WASM as base64 data URI for true single-file HTML
- Add JSON validation indicators (green/red border on valid/invalid)
- Support reverse operation (unflatten) for round-trip testing

### Code review instructions

**Files:**
- `/home/manuel/code/wesen/2026-04-14--wasm-transcript-conversation/jsonflatten/wasm/main.go`
- `/home/manuel/code/wesen/2026-04-14--wasm-transcript-conversation/jsonflatten/web/index.html`

**Build and test:**
```bash
cd jsonflatten
make wasm
make web
python3 -m http.server 8888 &
# Open http://localhost:8888/web/ in browser
```

**Screenshot evidence:**
- `wasm-json-flattener-ui.png` - Initial UI load
- `wasm-json-flattener-working.png` - Flattening working correctly

**Commit:** `6dfaea0` - "Phase 3-4: WASM target and web interface with syscall/js bindings"

### Technical details

**WASM bridge code:**
```go
func main() {
    js.Global().Set("flattenJSON", js.FuncOf(flattenJSONWrapper))
    select {} // Keep running
}

func flattenJSONWrapper(this js.Value, args []js.Value) any {
    // Parse input, call flatten.FlattenJSON(), return result
}
```


---

## Step 5: TinyGo WASM Implementation (Bonus)

This step explores using TinyGo instead of standard Go for WASM compilation. TinyGo produces significantly smaller binaries at the cost of a different JavaScript interop API and limited standard library support.

### Prompt Context

**User prompt (verbatim):** "Use tinygo?"

**Assistant interpretation:** Investigate TinyGo as an alternative to standard Go for WASM compilation, comparing binary sizes and interop approaches.

**Inferred user intent:** Understand the tradeoffs between TinyGo and standard Go for browser-based WASM, particularly regarding file size which is important for web distribution.

### What I did

1. Installed TinyGo 0.40.1 (latest version supporting Go 1.25)
2. Attempted to build existing WASM code - failed due to `syscall/js` incompatibility
3. Researched TinyGo's WASM interop model (`//go:export` vs `syscall/js`)
4. Created new `wasm-tiny/main.go` with TinyGo-compatible exports:
   - `//go:export flattenJSON` - exports function to JavaScript
   - `//go:export getOutputBuffer` - exports helper for memory access
   - Direct WASM memory manipulation via pointers
5. Built with: `tinygo build -target wasm-unknown -gc=leaking -no-debug`
6. **Result: 171KB** (vs 3.1MB for standard Go) - **95% size reduction!**
7. Created `web/tinygo.html` with WASI polyfill and memory-based interop
8. Updated Makefile with `wasm-tiny` and `web-tiny` targets
9. Updated README with TinyGo comparison table
10. Copied all source files to ticket `sources/` directory for archival

**Commands run:**
```bash
# Install TinyGo 0.40.1
cd /tmp && wget https://github.com/tinygo-org/tinygo/releases/download/v0.40.1/tinygo0.40.1.linux-amd64.tar.gz
tar -xzf tinygo0.40.1.linux-amd64.tar.gz
mkdir -p jsonflatten/tools && cp -r /tmp/tinygo/* jsonflatten/tools/

# Build with TinyGo
./tools/bin/tinygo build -o jsonflatten-tiny.wasm -target wasm-unknown -gc=leaking -no-debug ./wasm-tiny/

# Compare sizes
ls -lh jsonflatten*.wasm
# Standard Go: 3.1M
# TinyGo: 171K
```

### Why

TinyGo is designed for constrained environments (microcontrollers, WebAssembly) and uses LLVM to produce optimized, small binaries. The tradeoff is limited standard library support and a different interop model.

### What worked

- TinyGo 0.40.1 installed and working with Go 1.25
- Successfully compiled the flatten package with TinyGo
- Achieved dramatic size reduction: **171KB vs 3.1MB (95% smaller)**
- `//go:export` directive correctly exported functions
- WASI polyfill provided sufficient runtime for the module
- Memory-based interop worked correctly

**Binary size comparison:**
```
Standard Go:  3,226,548 bytes (3.1 MB)
TinyGo:         174,816 bytes (171 KB)
Reduction:      3,051,732 bytes (94.6% smaller)
```

### What didn't work

**`syscall/js` incompatibility:**
TinyGo does not support Go's `syscall/js` package. The initial attempt to build `./wasm` with TinyGo failed because it imports `syscall/js`.

**Solution:** Created separate `wasm-tiny/` directory with TinyGo-compatible code using `//go:export` instead.

**WASI imports:**
Even with `-target wasm-unknown`, TinyGo still imports some WASI functions (`fd_write`, `fd_close`, etc.).

**Solution:** Implemented a minimal WASI polyfill in JavaScript that satisfies these imports without full WASI runtime.

### What I learned

1. **TinyGo vs Standard Go interop models:**
   - Standard Go: `syscall/js` with `js.Value` objects, garbage collected
   - TinyGo: `//go:export` with raw memory pointers, manual memory management

2. **Memory layout in TinyGo WASM:**
   - Data is passed via pointers to WASM linear memory
   - JavaScript writes to memory, calls exported function, reads result from memory
   - No automatic string conversion - manual encoding/decoding required

3. **Build flags for smallest binary:**
   - `-target wasm-unknown` - bare WASM without WASI (still has some imports)
   - `-gc=leaking` - simple garbage collector (no GC runtime overhead)
   - `-no-debug` - strip debug symbols

4. **WASI polyfill requirements:**
   ```javascript
   const wasiPolyfill = {
       fd_write: (fd, iovs, iovsLen, nwritten) => { /* console output */ },
       fd_close: () => 0,
       proc_exit: (code) => { /* handle exit */ }
   };
   ```

### What was tricky to build

**Memory management:**
TinyGo's `//go:export` requires manual memory handling. The function signature uses raw pointers:

```go
//go:export flattenJSON
func flattenJSON(inputPtr *byte, inputLen int32) *byte {
    // Read from WASM memory
    input := make([]byte, inputLen)
    for i := int32(0); i < inputLen; i++ {
        input[i] = *(*byte)(addUnsafe(inputPtr, i))
    }
    // ... process ...
    // Write to global buffer and return pointer
    return &outputBuffer[0]
}
```

JavaScript side:
```javascript
// Write input to WASM memory
const encoder = new TextEncoder();
const inputBytes = encoder.encode(input);
const mem = new Uint8Array(wasmMemory.buffer);
mem.set(inputBytes, inputOffset);

// Call exported function
const outputPtr = wasmModule.exports.flattenJSON(inputOffset, inputBytes.length);

// Read output from WASM memory
const outputView = new Uint8Array(wasmMemory.buffer, outputPtr, maxLen);
```

This is more complex than standard Go's `syscall/js` where strings are passed directly.

### What warrants a second pair of eyes

- The WASI polyfill is minimal - may not cover all edge cases
- Memory allocation strategy (fixed offset at end of memory) is simple but not robust
- Global output buffer (64KB) limits maximum output size
- No malloc/free from WASM side - could leak memory in more complex scenarios

### What should be done in the future

1. Implement proper malloc/free using TinyGo's exported allocator functions
2. Add streaming JSON processing for large files
3. Compare performance between TinyGo and standard Go WASM
4. Add TinyGo build to CI/CD pipeline
5. Create automated size regression tests

### Code review instructions

**Files to review:**
- `/home/manuel/code/wesen/2026-04-14--wasm-transcript-conversation/jsonflatten/wasm-tiny/main.go` - TinyGo entry point
- `/home/manuel/code/wesen/2026-04-14--wasm-transcript-conversation/jsonflatten/web/tinygo.html` - JavaScript interop
- `/home/manuel/code/wesen/2026-04-14--wasm-transcript-conversation/jsonflatten/Makefile` - TinyGo build targets

**Build and test:**
```bash
cd jsonflatten
make wasm-tiny
make web-tiny
python3 -m http.server 8888
# Open http://localhost:8888/web/tinygo.html
```

**Compare sizes:**
```bash
ls -lh jsonflatten*.wasm
# Standard: 3.1M
# TinyGo: 171K
```

### Technical details

**TinyGo build command:**
```bash
tinygo build \
    -o jsonflatten-tiny.wasm \
    -target wasm-unknown \
    -gc=leaking \
    -no-debug \
    ./wasm-tiny/
```

**Interop comparison:**

| Aspect | Standard Go | TinyGo |
|--------|-------------|--------|
| Export directive | `js.Global().Set()` | `//go:export` |
| Data passing | `js.Value` (strings, objects) | Raw memory pointers |
| Runtime size | ~3MB | ~171KB |
| Stdlib support | Full | Limited |
| GC | Go runtime | `-gc=leaking` or custom |

**Files archived in ticket:**
- `sources/wasm-tiny/main.go` - TinyGo implementation
- `sources/web/tinygo.html` - Browser UI for TinyGo version
- `sources/Makefile` - Build automation
- `sources/README.md` - Documentation with TinyGo section
- All Go source code preserved in `sources/`

