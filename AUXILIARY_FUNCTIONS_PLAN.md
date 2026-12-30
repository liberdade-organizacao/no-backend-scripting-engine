# Auxiliary Functions Analysis & Sharing Plan

## Overview

This document analyzes all available auxiliary functions in the scripting engine and proposes how to share utility functionality across WASM (Go/Rust) and Lua implementations.

---

## Current State Summary

### 1. Lua Auxiliary Functions (in `common/luavm.go`)

#### String Processing
| Function | Description | Signature |
|----------|-------------|-----------|
| `split_string(inlet, sep)` | Split string by separator | `(str, sep) → list` |
| `parse_url_params(raw_param)` | Parse URL query parameters | `(str) → map` |
| `is_empty(t)` | Check if table is empty | `(any) → bool` |

#### Data Format Conversions
| Function | Description | Signature |
|----------|-------------|-----------|
| `from_recfile(raw_recfile)` | Convert REC file to array of records | `(str) → list[map]` |
| `to_recfile(recs, title)` | Convert records to REC file format | `(list[map], str) → str` |

#### Cryptographic Functions
| Function | Description | Signature |
|----------|-------------|-----------|
| `encode_base64(str)` | Encode string to base64 | `(str) → str` |
| `decode_base64(b64str)` | Decode base64 string | `(str) → str?` |
| `encode_jwt_secret(secret)` | Encode JWT with HS256 signing | `(secret) → token?` |
| `decode_jwt_secret(token)` | Decode JWT and extract secret | `(token) → secret?` |
| `encode_branca_secret(secret)` | Encode Branca token (Brazilian standard) | `(secret) → token?` |
| `decode_branca_secret(token)` | Decode Branca token | `(token) → secret?` |

#### Date/Time Functions
| Function | Description | Signature |
|----------|-------------|-----------|
| `now()` | Get current timestamp string | `() → ISO8601str` |
| `compare_timestamps(a, b)` | Compare two timestamps | `(str, str) → -1\|0\|1` |

#### File System Operations
| Function | Description | Signature |
|----------|-------------|-----------|
| `upload_user_file(appId, userId, filename, contents)` | Upload file for a user | `(appId, userId, name, content) → nil?` |
| `upload_file(appId, filename, contents)` | Upload global app file | `(appId, name, content) → nil?` |
| `download_user_file(appId, userId, filename)` | Download user file | `(appId, userId, name) → str?` |
| `download_file(appId, filename)` | Download global app file | `(appId, name) → str?` |
| `check_user_file(appId, userId, filename)` | Check if user file exists | `(appId, userId, name) → bool` |
| `check_file(appId, filename)` | Check if global file exists | `(appId, name) → bool` |
| `delete_user_file(appId, userId, filename)` | Delete user file | `(appId, userId, name) → bool` |
| `delete_file(appId, filename)` | Delete global app file | `(appId, name) → bool` |

#### User Management Functions
| Function | Description | Signature |
|----------|-------------|-----------|
| `user_email_to_id(email)` | Get user ID from email | `(email) → id?` |
| `user_id_to_email(id)` | Get email from user ID | `(id) → email?` |
| `get_user_id(userId)` | Get current user's own ID | `(any) → userId` |

---

### 2. WASM Auxiliary Functions (Go/Rust Implementation)

The WASM runtime requires specific exported functions with particular signatures:

#### Required WASM Exports
| Function | Signature | Purpose |
|----------|-----------|---------|
| `allocate(size)` | `(u32) → u32` | Allocate memory for input/output data |
| `deallocate(ptr, size)` | `(u32, u32) → void` | Free allocated memory |
| `boot(inlet_ptr, inlet_size)` | `(u32, u32) → outlet_packed_u64` | Execute script action |

#### WASM Data Protocol
- **Input**: String passed as pointer + length to allocated buffer
- **Output**: Packed uint64 = `(ptr << 32) | size` where:
  - `ptr`: Pointer to output string in memory
  - `size`: Length of output string

#### Internal WASM Utilities (Not exported, used by runtime)
| Function | Purpose | Go/Rust Equivalent |
|----------|---------|-------------------|
| `ptrToString(ptr, size)` | Convert pointer+size to string | Rust: `unsafe fn ptr_to_string` |
| `stringToPtr(s)` | Convert string to `(ptr, size)` tuple | Handled via C APIs in Go/Rust |

---

## Proposed Auxiliary Function Sharing Plan

### Strategy

1. **Centralize Common Utilities**: Create a shared Go module with utilities usable by WASM (Go and Rust)
2. **Document All Available Functions**: Maintain a canonical list of all auxiliary functions across all languages
3. **Create Language Adapters**: Build wrappers that expose Lua-style APIs from WASM implementations
4. **Shared Type Definitions**: Use common interfaces for data structures used across all runtimes

---

### Implementation Plan

#### Phase 1: Documentation & Standardization

**Action Items:**
- [ ] Create `auxiliary_functions.go` - Central registry of all available functions
- [ ] Document function signatures and expected behavior
- [ ] Define interface contracts between runtime and user code

#### Phase 2: Lua Function Export

**Goal**: Make WASM functions accessible from Lua scripts

**Implementation:**
```go
// In common/luavm.go - Add to SETUP_SCRIPT

function boot_with_helpers(inlet)
    -- Call internal WASM helpers first
    local outlet = wasm_helpers.boot(inlet)
    return outlet
end

-- Make available as helper library
io.wasm_helpers = {
    boot = _G["boot"],  -- Exported from Go
}
```

#### Phase 3: Common Helper Functions for WASM

**To add to both Go and Rust WASM implementations:**

| Function | Description | Why Needed |
|----------|-------------|------------|
| `validate_input(input)` | Validate input string format | Consistent error handling |
| `encode_output(output, size)` | Prepare output in WASM protocol format | Unified interface |
| `create_error_response(msg)` | Create standardized error response | Better error reporting |
| `get_current_timestamp()` | Get current time | Share with Lua's `now()` |
| `hash_string(data, algorithm="sha256")` | Hash arbitrary string | Common crypto utility |

#### Phase 4: Cross-Language API Surface

**Define a common interface:**

```go
// Interface for WASM runtimes
type ActionRuntime interface {
    Allocate(size uint32) uint32
    Deallocate(ptr, size uint32)
    Boot(inletPtr, inletSize uint64) (outletPtr, outletSize uint64)
    ValidateInput(input string) bool
    GetErrorInfo() map[string]interface{}
}

// Shared helper module
type Helpers struct {
    TimestampFormat      string // "2006-01-02T15:04:05"
    SupportedAlgorithms  []string // ["sha256", "md5"]
}
```

---

## Detailed Function-by-Function Mapping

### Cryptographic Functions

| Language | Current Implementation | Notes |
|----------|------------------------|--------|
| Lua | `jwt`, `branca` libraries | Well-tested, production-ready |
| WASM (Go) | Not yet implemented | Needs implementation for parity |
| WASM (Rust) | Not yet implemented | Would use `jsonwebtoken` crate equivalent |

**Priority**: JWT and Branca functions should be shared between Lua and WASM

---

### Date/Time Functions

| Function | Lua Signature | WASM Implementation | Status |
|----------|---------------|---------------------|--------|
| `now()` | `() → ISO8601str` | Go/Rust: `time.Now().Format(...)` | ✅ Compatible |
| `compare_timestamps(a, b)` | `(str, str) → -1\|0\|1` | String comparison | ✅ Compatible |

---

### File Operations

**Challenge**: WASM runs in isolated memory space; cannot directly access host filesystem.

**Solution Pattern**:
```go
// WASM script passes data to Lua handler via inlet/outlet protocol
// Handler executes file I/O and returns result back to WASM

function upload_file_to_storage(path, content)
    -- Content passed through WASM inlet
    -- Actual storage happens in Go/Rust backend
end
```

---

## Action Items (Not Implemented Yet)

1. **Create shared helper module** (`helpers.go`) with:
   - Base64 encoding/decoding
   - Timestamp formatting
   - Common validation functions
   - Error creation utilities

2. **Update WASM examples** to show how to call Lua-style helpers from Go/Rust

3. **Document all function signatures** in a shared API surface document

4. **Consider adding new utility functions**:
   - String manipulation (trim, substring, contains)
   - JSON serialization/deserialization
   - UUID generation
   - File size operations

---

## Conclusion

The plan identifies all current auxiliary functions in Lua and proposes how to expose similar functionality in WASM (Go/Rust) implementations. The key challenge is that WASM's memory model requires different patterns than Lua, but with careful interface design, we can provide parity in developer experience.

**Next Steps**: Review this document with the team and prioritize which functions to implement first for cross-language compatibility.
