# solg

A Solidity compiler written in Go, targeting EVM bytecode.

## Goals

- Compile Solidity source code to EVM bytecode and ABI JSON
- Implement the core Solidity language specification (targeting Solidity 0.8.x)
- Produce correct, deployable contract bytecode
- Provide clear, helpful compiler error messages

## Compiler Architecture

The compiler follows a traditional multi-phase pipeline:

```
Source Code (.sol)
    │
    ▼
┌──────────┐
│  Lexer   │  Tokenizes source text into a stream of tokens
└──────────┘
    │
    ▼
┌──────────┐
│  Parser  │  Builds an Abstract Syntax Tree (AST) from tokens
└──────────┘
    │
    ▼
┌──────────────────┐
│ Semantic Analysis │  Type checking, name resolution, scope analysis
└──────────────────┘
    │
    ▼
┌──────────────┐
│ IR Generation │  Lowers AST to a simpler intermediate representation
└──────────────┘
    │
    ▼
┌──────────────┐
│   Codegen    │  Emits EVM bytecode from IR
└──────────────┘
    │
    ▼
EVM Bytecode + ABI JSON
```

### Phase Details

**1. Lexer (Tokenizer)**
- Reads UTF-8 source files
- Produces tokens: keywords, identifiers, literals (int, string, hex, address), operators, punctuation
- Tracks source positions for error reporting
- Handles comments (single-line `//` and multi-line `/* */`)

**2. Parser**
- Recursive descent parser producing an AST
- Handles Solidity grammar: pragma directives, import statements, contracts, interfaces, libraries, structs, enums, functions, modifiers, events, errors, state variables, and expressions
- Reports syntax errors with file/line/column positions

**3. Semantic Analysis**
- Name resolution and scope management (contract scope, function scope, block scope)
- Type checking and type inference
- Inheritance resolution (linearization via C3)
- Visibility and mutability checks (`public`, `private`, `view`, `pure`, `payable`)
- Storage vs memory vs calldata validation
- Constant expression evaluation

**4. IR Generation**
- Lowers the typed AST to a flat intermediate representation
- Resolves storage layout (slot assignment for state variables)
- Generates function selectors (first 4 bytes of keccak256 of signature)
- Handles ABI encoding/decoding logic

**5. Code Generation**
- Emits EVM bytecode (opcodes)
- Generates contract creation code (constructor) and runtime code
- Produces the contract ABI as JSON
- Outputs combined JSON or separate `.bin` and `.abi` files

## Project Structure

```
solg/
├── cmd/
│   └── solg/
│       └── main.go              # CLI entry point
├── pkg/
│   ├── lexer/
│   │   ├── lexer.go             # Tokenizer implementation
│   │   ├── lexer_test.go
│   │   ├── token.go             # Token types and definitions
│   │   └── position.go          # Source position tracking
│   ├── parser/
│   │   ├── parser.go            # Recursive descent parser
│   │   ├── parser_test.go
│   │   └── errors.go            # Parse error types
│   ├── ast/
│   │   ├── ast.go               # AST node definitions
│   │   ├── visitor.go           # AST visitor pattern
│   │   └── print.go             # AST pretty printing (debug)
│   ├── types/
│   │   ├── types.go             # Type system (uint256, address, bool, bytes, etc.)
│   │   ├── check.go             # Type checker
│   │   └── check_test.go
│   ├── analyzer/
│   │   ├── analyzer.go          # Semantic analysis orchestration
│   │   ├── scope.go             # Scope and symbol table
│   │   ├── resolver.go          # Name resolution
│   │   └── analyzer_test.go
│   ├── ir/
│   │   ├── ir.go                # Intermediate representation definitions
│   │   ├── builder.go           # IR builder (AST -> IR lowering)
│   │   └── builder_test.go
│   ├── codegen/
│   │   ├── codegen.go           # EVM bytecode generation
│   │   ├── codegen_test.go
│   │   ├── opcodes.go           # EVM opcode definitions
│   │   ├── abi.go               # ABI JSON generation
│   │   └── layout.go            # Storage layout computation
│   └── compiler/
│       ├── compiler.go          # Top-level compiler pipeline
│       └── output.go            # Output formatting (JSON, bin, abi)
├── testdata/
│   ├── simple_storage.sol       # Test contracts
│   ├── erc20.sol
│   └── ...
├── go.mod
├── go.sum
├── Makefile
├── LICENSE
└── README.md
```

## Roadmap

### Milestone 1 — Lexer & Token Stream
- [ ] Define all Solidity token types (keywords, operators, literals)
- [ ] Implement lexer with source position tracking
- [ ] Handle numeric literals (decimal, hex), string literals, address literals
- [ ] Handle single-line and multi-line comments
- [ ] Comprehensive lexer tests

### Milestone 2 — Parser & AST
- [ ] Define AST node types for all major Solidity constructs
- [ ] Parse pragma directives
- [ ] Parse contract, interface, and library declarations
- [ ] Parse state variables and function declarations
- [ ] Parse statements (if, for, while, return, emit, revert, etc.)
- [ ] Parse expressions (arithmetic, comparison, assignment, function calls, member access)
- [ ] Parse type names (elementary types, mappings, arrays, user-defined)
- [ ] Error recovery to report multiple parse errors

### Milestone 3 — Semantic Analysis
- [ ] Build symbol tables and scopes
- [ ] Resolve names (variables, functions, contracts, types)
- [ ] Implement type checking for expressions and statements
- [ ] Validate function visibility and state mutability
- [ ] Validate storage/memory/calldata usage
- [ ] Resolve inheritance (C3 linearization)
- [ ] Evaluate constant expressions

### Milestone 4 — Code Generation (Basic)
- [ ] Define EVM opcodes
- [ ] Generate contract creation (init) code
- [ ] Generate runtime code with function dispatcher
- [ ] Generate code for basic functions (arithmetic, storage reads/writes)
- [ ] Compute storage layout for state variables
- [ ] Generate ABI JSON output
- [ ] Compile and deploy a minimal "SimpleStorage" contract to a local EVM

### Milestone 5 — Expanded Language Support
- [ ] Events and logging (LOG0-LOG4)
- [ ] Modifiers
- [ ] Structs and enums
- [ ] Mappings and dynamic arrays
- [ ] Error handling (require, revert, assert, try/catch)
- [ ] Inheritance and virtual/override
- [ ] Interfaces and abstract contracts
- [ ] ABI encoding/decoding for complex types

### Milestone 6 — Advanced Features
- [ ] Libraries and using-for
- [ ] Inline assembly (Yul subset)
- [ ] Receive and fallback functions
- [ ] Contract creation via `new`
- [ ] Low-level calls (call, delegatecall, staticcall)
- [ ] Optimization passes

## Building

```bash
go build -o solg ./cmd/solg
```

## Usage

```bash
# Compile a Solidity file
./solg compile contract.sol

# Output bytecode and ABI
./solg compile --output-dir ./out contract.sol
```

## Testing

```bash
go test ./...
```

## License

MIT
