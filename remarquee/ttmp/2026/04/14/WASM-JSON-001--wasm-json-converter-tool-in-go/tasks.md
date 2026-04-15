# Tasks

## Phase 1: Core Library ✅

- [x] Create ticket workspace with docmgr
- [x] Write design document
- [x] Initialize diary
- [x] Initialize Go module (`go mod init jsonflatten`)
- [x] Implement `pkg/flatten/flatten.go` with recursive algorithm
- [x] Write comprehensive unit tests (`flatten_test.go`)
- [x] Validate with sample JSON inputs

## Phase 2: CLI Tool ✅

- [x] Create `cmd/jsonflatten/main.go`
- [x] Add flag parsing (separator, prefix, pretty, brackets, max-depth)
- [x] Implement stdin/file reading
- [x] Test with various JSON files

## Phase 3: WASM Target (Standard Go) ✅

- [x] Create `wasm/main.go` with syscall/js bindings
- [x] Implement `flattenJSON()` JavaScript-exposed function
- [x] Implement `flattenJSONPretty()` function
- [x] Test WASM compilation (`GOOS=js GOARCH=wasm go build`)
- [x] Copy `wasm_exec.js` runtime

## Phase 4: Web Interface (Standard Go) ✅

- [x] Create `web/index.html` self-contained interface
- [x] Add UI for input/output/error display
- [x] Add example loaders
- [x] Test browser functionality with Playwright

## Phase 5: Build Automation ✅

- [x] Create Makefile with build/wasm/web/test targets
- [x] Ensure reproducible builds

## Phase 6: Documentation ✅

- [x] Write README with installation and usage
- [x] Create Obsidian vault ARTICLE note with detailed technical information
- [x] Create Obsidian vault PROJ note with project summary
- [x] Update vocabulary in docmgr
- [x] Validate with docmgr doctor

## Phase 7: TinyGo WASM (Bonus) ✅

- [x] Install TinyGo 0.40.1
- [x] Research TinyGo WASM interop model (`//go:export`)
- [x] Create `wasm-tiny/main.go` with TinyGo-compatible exports
- [x] Build with TinyGo (`-target wasm-unknown -gc=leaking -no-debug`)
- [x] **Achieve 95% size reduction: 3.1MB → 171KB**
- [x] Create `web/tinygo.html` with WASI polyfill
- [x] Update Makefile with `wasm-tiny` and `web-tiny` targets
- [x] Update README with TinyGo comparison
- [x] Archive all source files to ticket `sources/` directory

## Final Delivery

- [x] Upload to reMarkable (optional - user preference)

## Status

**All phases complete. Project delivered with TinyGo optimization.**

**Key deliverables:**
- ✅ Native CLI binary (`jsonflatten`)
- ✅ WebAssembly module - Standard Go (`jsonflatten.wasm` - 3.1MB)
- ✅ WebAssembly module - TinyGo (`jsonflatten-tiny.wasm` - 171KB, 95% smaller)
- ✅ Self-contained HTML interface - Standard Go (`web/index.html`)
- ✅ Self-contained HTML interface - TinyGo (`web/tinygo.html`)
- ✅ Comprehensive test suite (18 tests, all passing)
- ✅ Build automation (Makefile with standard and TinyGo targets)
- ✅ Technical documentation (Obsidian vault notes)
- ✅ Complete source archive in ticket `sources/`

**Repository:** `/home/manuel/code/wesen/2026-04-14--wasm-transcript-conversation/jsonflatten`

**Obsidian vault notes:**
- Article: `Projects/2026/04/15/ARTICLE - Building a Dual-Target Go CLI and WASM JSON Tool with Reusable Core Package.md`
- Project: `Projects/2026/04/15/PROJ - JSON Flattener - Go WASM JSON Conversion Tool.md`

**Size comparison:**
```
Standard Go WASM:  3,226,548 bytes (3.1 MB)
TinyGo WASM:         174,816 bytes (171 KB)
Size reduction:      3,051,732 bytes (94.6% smaller)
```
