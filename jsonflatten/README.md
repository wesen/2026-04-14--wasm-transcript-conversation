# JSON Flattener

A Go-based tool that flattens nested JSON structures into dot-notation key-value pairs. Works as both a CLI utility and a WebAssembly module for browser usage.

## Features

- **Nested Object Flattening**: `{"user": {"name": "John"}}` → `{"user.name": "John"}`
- **Array Indexing**: `{"items": ["a", "b"]}` → `{"items.0": "a", "items.1": "b"}`
- **Configurable Separators**: Use `.`, `_`, or any custom separator
- **Key Prefixing**: Add prefixes to all output keys
- **Depth Limiting**: Limit flattening recursion depth
- **Bracket Notation**: Optional array bracket syntax `items[0]`
- **Pretty Printing**: Formatted JSON output

## Installation

### CLI Binary

```bash
# Build from source
make build

# Or install to GOPATH/bin
make install
```

## Usage

### CLI

```bash
# From stdin
echo '{"user":{"name":"John"}}' | jsonflatten

# From file
jsonflatten input.json

# Pretty print
jsonflatten -pretty input.json

# Custom separator
jsonflatten -separator="_" input.json

# With prefix
jsonflatten -prefix="CONFIG" input.json

# Use brackets for arrays
jsonflatten -brackets input.json

# Limit depth
jsonflatten -max-depth=2 input.json
```

### WebAssembly

```bash
# Build WASM module
make wasm

# Copy the Go WASM runtime (run once)
cp "$(go env GOROOT)/misc/wasm/wasm_exec.js" .

# Start a web server and open the HTML interface
python3 -m http.server 8888
# Open: http://localhost:8888/web/
```

## Build

```bash
# Build everything
make all

# Build CLI only
make build

# Build WASM only (standard Go - 3.1MB)
make wasm

# Build WASM only (TinyGo - ~171KB, 95% smaller)
make wasm-tiny

# Build web components (standard Go)
make web

# Build web components (TinyGo)
make web-tiny

# Run tests
make test

# Format code
make fmt

# Clean artifacts
make clean
```

### TinyGo vs Standard Go WASM

| Compiler | Size | Best For |
|----------|------|----------|
| Standard Go | ~3.1 MB | Full stdlib, familiar `syscall/js` API |
| TinyGo | ~171 KB | Web distribution, embedded systems |

Use **TinyGo** when binary size matters. Use **standard Go** when you need full standard library support.

**Note:** TinyGo is downloaded automatically on first use (`make wasm-tiny`). It's not included in the repository (see `.gitignore`).

## Project Structure

```
jsonflatten/
├── cmd/jsonflatten/      # CLI entry point
│   └── main.go
├── pkg/flatten/           # Core flattening logic
│   ├── flatten.go         # Algorithm implementation
│   └── flatten_test.go    # Unit tests
├── wasm/                  # WASM (Standard Go - 3.1MB)
│   └── main.go            # syscall/js bindings
├── wasm-tiny/             # WASM (TinyGo - 171KB)
│   └── main.go            # //go:export bindings
├── web/                   # Web interface
│   ├── index.html         # Standard Go UI
│   └── tinygo.html        # TinyGo UI with WASI polyfill
├── Makefile               # Build automation
├── README.md              # Documentation
├── go.mod                 # Go module
├── .gitignore             # Excludes tools/, binaries
├── wasm_exec.js           # Go WASM runtime (copied from GOROOT)
├── jsonflatten.wasm       # Compiled WASM (Standard Go)
└── jsonflatten-tiny.wasm  # Compiled WASM (TinyGo, 95% smaller)
```

## API

### Go Package

```go
import "jsonflatten/pkg/flatten"

// Flatten a map
cfg := &flatten.Config{
    Separator: ".",
    Prefix:    "",
    MaxDepth:  0,
}
result, err := flatten.Flatten(inputMap, cfg)

// Flatten JSON bytes
result, err := flatten.FlattenJSON(inputJSON, cfg)

// Pretty print
result, err := flatten.FlattenJSONPretty(inputJSON, cfg)
```

### JavaScript (WASM)

```javascript
// Load WASM
const go = new Go();
const result = await WebAssembly.instantiateStreaming(
    fetch('jsonflatten.wasm'),
    go.importObject
);
go.run(result.instance);

// Flatten JSON
const output = flattenJSON('{"user":{"name":"John"}}');
// Returns: '{"user.name":"John"}'

// Pretty print
const pretty = flattenJSONPretty('{"user":{"name":"John"}}');
```

## Examples

### Input
```json
{
  "company": {
    "name": "Acme Corp",
    "employees": [
      {"name": "Alice", "role": "developer"},
      {"name": "Bob", "role": "manager"}
    ],
    "address": {
      "city": "San Francisco",
      "location": {"lat": 37.7749, "lng": -122.4194}
    }
  }
}
```

### Output (default)
```json
{
  "company.name": "Acme Corp",
  "company.employees.0.name": "Alice",
  "company.employees.0.role": "developer",
  "company.employees.1.name": "Bob",
  "company.employees.1.role": "manager",
  "company.address.city": "San Francisco",
  "company.address.location.lat": 37.7749,
  "company.address.location.lng": -122.4194
}
```

### Output (with brackets)
```json
{
  "company.name": "Acme Corp",
  "company.employees[0].name": "Alice",
  "company.employees[0].role": "developer",
  "company.employees[1].name": "Bob",
  "company.employees[1].role": "manager"
}
```

## Development

```bash
# Run tests
go test ./pkg/flatten/... -v

# Run with race detection
go test -race ./...

# Run benchmarks
go test -bench=. -benchmem ./pkg/flatten/

# Format code
gofmt -w pkg/**/*.go cmd/**/*.go wasm/**/*.go
```

## Web Interface

The web interface provides a visual JSON flattener running entirely in the browser:

1. Open `web/index.html` in a browser via HTTP server (WASM cannot be loaded via `file://`)
2. Enter or paste JSON in the left panel
3. Configure options (separator, prefix, brackets, pretty print)
4. Click "Flatten JSON"
5. Copy result from right panel

All processing happens client-side using WebAssembly. No data is sent to any server.

## Browser Compatibility

Requires a modern browser with WebAssembly support:
- Chrome 57+
- Firefox 52+
- Safari 11+
- Edge 16+

## License

MIT
