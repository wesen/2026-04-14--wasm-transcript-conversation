# Tasks

## Phase 1: Core Library

- [x] Create ticket workspace with docmgr
- [x] Write design document
- [x] Initialize diary
- [ ] Initialize Go module (`go mod init jsonflatten`)
- [ ] Implement `pkg/flatten/flatten.go` with recursive algorithm
- [ ] Write comprehensive unit tests (`flatten_test.go`)
- [ ] Validate with sample JSON inputs

## Phase 2: CLI Tool

- [ ] Create `cmd/jsonflatten/main.go`
- [ ] Add flag parsing (separator, prefix, pretty)
- [ ] Implement stdin/file reading
- [ ] Test with various JSON files

## Phase 3: WASM Target

- [ ] Create `wasm/main.go` with syscall/js bindings
- [ ] Implement `flattenJSON()` JavaScript-exposed function
- [ ] Test WASM compilation (`GOOS=js GOARCH=wasm go build`)

## Phase 4: Web Interface

- [ ] Create `web/index.html` self-contained interface
- [ ] Embed wasm_exec.js runtime
- [ ] Add UI for input/output/error display
- [ ] Test browser functionality

## Phase 5: Build Automation

- [ ] Create Makefile with build/wasm/web/test targets
- [ ] Ensure reproducible builds

## Phase 6: Documentation

- [ ] Write README with installation and usage
- [ ] Document WASM embedding approach
- [ ] Add example JSON files
- [ ] Validate with docmgr doctor

## Final

- [ ] Upload to reMarkable
