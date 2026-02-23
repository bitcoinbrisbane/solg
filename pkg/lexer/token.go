package lexer

import "strconv"

// Token represents a lexical token type.
type Token int

const (
	// Special tokens
	ILLEGAL Token = iota
	EOF
	COMMENT

	literal_beg
	IDENT          // identifiers: myVar, balances, etc.
	INT_LIT        // integer literals: 42, 1_000
	HEX_LIT        // hex literals: 0xFF, 0x1234
	STRING_LIT     // string literals: "hello"
	HEX_STRING_LIT // hex string literals: hex"001122"
	literal_end

	operator_beg
	// Arithmetic
	ADD // +
	SUB // -
	MUL // *
	QUO // /
	REM // %
	EXP // **

	// Comparison
	EQL // ==
	NEQ // !=
	LSS // <
	GTR // >
	LEQ // <=
	GEQ // >=

	// Logical
	LAND // &&
	LOR  // ||
	NOT  // !

	// Bitwise
	AND    // &
	OR     // |
	XOR    // ^
	TILDE  // ~
	SHL    // <<
	SHR    // >>

	// Assignment
	ASSIGN     // =
	ADD_ASSIGN // +=
	SUB_ASSIGN // -=
	MUL_ASSIGN // *=
	QUO_ASSIGN // /=
	REM_ASSIGN // %=
	AND_ASSIGN // &=
	OR_ASSIGN  // |=
	XOR_ASSIGN // ^=
	SHL_ASSIGN // <<=
	SHR_ASSIGN // >>=

	// Increment/Decrement
	INC // ++
	DEC // --
	operator_end

	// Punctuation
	LPAREN    // (
	RPAREN    // )
	LBRACE    // {
	RBRACE    // }
	LBRACKET  // [
	RBRACKET  // ]
	SEMICOLON // ;
	COMMA     // ,
	PERIOD    // .
	ARROW     // =>
	QUESTION  // ?
	COLON     // :

	keyword_beg
	// Solidity keywords
	PRAGMA
	SOLIDITY
	IMPORT
	AS
	FROM
	CONTRACT
	INTERFACE
	LIBRARY
	IS
	STRUCT
	ENUM
	FUNCTION
	MODIFIER
	CONSTRUCTOR
	FALLBACK
	RECEIVE
	EVENT
	ERROR
	EMIT
	REVERT
	MAPPING
	RETURNS
	RETURN
	IF
	ELSE
	FOR
	WHILE
	DO
	BREAK
	CONTINUE
	TRY
	CATCH
	THROW
	NEW
	DELETE
	USING
	ASSEMBLY
	TYPE

	// Visibility
	PUBLIC
	PRIVATE
	INTERNAL
	EXTERNAL

	// Mutability / state
	PURE
	VIEW
	PAYABLE
	CONSTANT
	IMMUTABLE

	// Data location
	MEMORY
	STORAGE
	CALLDATA

	// Modifiers
	ABSTRACT
	VIRTUAL
	OVERRIDE
	ANONYMOUS
	INDEXED

	// Boolean literals (treated as keywords)
	TRUE
	FALSE

	// Type keywords
	ADDRESS
	BOOL
	STRING_TYPE
	BYTES
	BYTES1
	BYTES2
	BYTES3
	BYTES4
	BYTES5
	BYTES6
	BYTES7
	BYTES8
	BYTES9
	BYTES10
	BYTES11
	BYTES12
	BYTES13
	BYTES14
	BYTES15
	BYTES16
	BYTES17
	BYTES18
	BYTES19
	BYTES20
	BYTES21
	BYTES22
	BYTES23
	BYTES24
	BYTES25
	BYTES26
	BYTES27
	BYTES28
	BYTES29
	BYTES30
	BYTES31
	BYTES32

	INT
	INT8
	INT16
	INT24
	INT32
	INT40
	INT48
	INT56
	INT64
	INT72
	INT80
	INT88
	INT96
	INT104
	INT112
	INT120
	INT128
	INT136
	INT144
	INT152
	INT160
	INT168
	INT176
	INT184
	INT192
	INT200
	INT208
	INT216
	INT224
	INT232
	INT240
	INT248
	INT256

	UINT
	UINT8
	UINT16
	UINT24
	UINT32
	UINT40
	UINT48
	UINT56
	UINT64
	UINT72
	UINT80
	UINT88
	UINT96
	UINT104
	UINT112
	UINT120
	UINT128
	UINT136
	UINT144
	UINT152
	UINT160
	UINT168
	UINT176
	UINT184
	UINT192
	UINT200
	UINT208
	UINT216
	UINT224
	UINT232
	UINT240
	UINT248
	UINT256
	keyword_end
)

var tokens = [...]string{
	ILLEGAL: "ILLEGAL",
	EOF:     "EOF",
	COMMENT: "COMMENT",

	IDENT:          "IDENT",
	INT_LIT:        "INT_LIT",
	HEX_LIT:        "HEX_LIT",
	STRING_LIT:     "STRING_LIT",
	HEX_STRING_LIT: "HEX_STRING_LIT",

	ADD: "+",
	SUB: "-",
	MUL: "*",
	QUO: "/",
	REM: "%",
	EXP: "**",

	EQL: "==",
	NEQ: "!=",
	LSS: "<",
	GTR: ">",
	LEQ: "<=",
	GEQ: ">=",

	LAND: "&&",
	LOR:  "||",
	NOT:  "!",

	AND:   "&",
	OR:    "|",
	XOR:   "^",
	TILDE: "~",
	SHL:   "<<",
	SHR:   ">>",

	ASSIGN:     "=",
	ADD_ASSIGN: "+=",
	SUB_ASSIGN: "-=",
	MUL_ASSIGN: "*=",
	QUO_ASSIGN: "/=",
	REM_ASSIGN: "%=",
	AND_ASSIGN: "&=",
	OR_ASSIGN:  "|=",
	XOR_ASSIGN: "^=",
	SHL_ASSIGN: "<<=",
	SHR_ASSIGN: ">>=",

	INC: "++",
	DEC: "--",

	LPAREN:    "(",
	RPAREN:    ")",
	LBRACE:    "{",
	RBRACE:    "}",
	LBRACKET:  "[",
	RBRACKET:  "]",
	SEMICOLON: ";",
	COMMA:     ",",
	PERIOD:    ".",
	ARROW:     "=>",
	QUESTION:  "?",
	COLON:     ":",

	PRAGMA:      "pragma",
	SOLIDITY:    "solidity",
	IMPORT:      "import",
	AS:          "as",
	FROM:        "from",
	CONTRACT:    "contract",
	INTERFACE:   "interface",
	LIBRARY:     "library",
	IS:          "is",
	STRUCT:      "struct",
	ENUM:        "enum",
	FUNCTION:    "function",
	MODIFIER:    "modifier",
	CONSTRUCTOR: "constructor",
	FALLBACK:    "fallback",
	RECEIVE:     "receive",
	EVENT:       "event",
	ERROR:       "error",
	EMIT:        "emit",
	REVERT:      "revert",
	MAPPING:     "mapping",
	RETURNS:     "returns",
	RETURN:      "return",
	IF:          "if",
	ELSE:        "else",
	FOR:         "for",
	WHILE:       "while",
	DO:          "do",
	BREAK:       "break",
	CONTINUE:    "continue",
	TRY:         "try",
	CATCH:       "catch",
	THROW:       "throw",
	NEW:         "new",
	DELETE:      "delete",
	USING:       "using",
	ASSEMBLY:    "assembly",
	TYPE:        "type",

	PUBLIC:    "public",
	PRIVATE:   "private",
	INTERNAL:  "internal",
	EXTERNAL:  "external",
	PURE:      "pure",
	VIEW:      "view",
	PAYABLE:   "payable",
	CONSTANT:  "constant",
	IMMUTABLE: "immutable",
	MEMORY:    "memory",
	STORAGE:   "storage",
	CALLDATA:  "calldata",

	ABSTRACT:  "abstract",
	VIRTUAL:   "virtual",
	OVERRIDE:  "override",
	ANONYMOUS: "anonymous",
	INDEXED:   "indexed",

	TRUE:  "true",
	FALSE: "false",

	ADDRESS:     "address",
	BOOL:        "bool",
	STRING_TYPE: "string",
	BYTES:       "bytes",
	BYTES1:      "bytes1",
	BYTES2:      "bytes2",
	BYTES3:      "bytes3",
	BYTES4:      "bytes4",
	BYTES5:      "bytes5",
	BYTES6:      "bytes6",
	BYTES7:      "bytes7",
	BYTES8:      "bytes8",
	BYTES9:      "bytes9",
	BYTES10:     "bytes10",
	BYTES11:     "bytes11",
	BYTES12:     "bytes12",
	BYTES13:     "bytes13",
	BYTES14:     "bytes14",
	BYTES15:     "bytes15",
	BYTES16:     "bytes16",
	BYTES17:     "bytes17",
	BYTES18:     "bytes18",
	BYTES19:     "bytes19",
	BYTES20:     "bytes20",
	BYTES21:     "bytes21",
	BYTES22:     "bytes22",
	BYTES23:     "bytes23",
	BYTES24:     "bytes24",
	BYTES25:     "bytes25",
	BYTES26:     "bytes26",
	BYTES27:     "bytes27",
	BYTES28:     "bytes28",
	BYTES29:     "bytes29",
	BYTES30:     "bytes30",
	BYTES31:     "bytes31",
	BYTES32:     "bytes32",

	INT:    "int",
	INT8:   "int8",
	INT16:  "int16",
	INT24:  "int24",
	INT32:  "int32",
	INT40:  "int40",
	INT48:  "int48",
	INT56:  "int56",
	INT64:  "int64",
	INT72:  "int72",
	INT80:  "int80",
	INT88:  "int88",
	INT96:  "int96",
	INT104: "int104",
	INT112: "int112",
	INT120: "int120",
	INT128: "int128",
	INT136: "int136",
	INT144: "int144",
	INT152: "int152",
	INT160: "int160",
	INT168: "int168",
	INT176: "int176",
	INT184: "int184",
	INT192: "int192",
	INT200: "int200",
	INT208: "int208",
	INT216: "int216",
	INT224: "int224",
	INT232: "int232",
	INT240: "int240",
	INT248: "int248",
	INT256: "int256",

	UINT:    "uint",
	UINT8:   "uint8",
	UINT16:  "uint16",
	UINT24:  "uint24",
	UINT32:  "uint32",
	UINT40:  "uint40",
	UINT48:  "uint48",
	UINT56:  "uint56",
	UINT64:  "uint64",
	UINT72:  "uint72",
	UINT80:  "uint80",
	UINT88:  "uint88",
	UINT96:  "uint96",
	UINT104: "uint104",
	UINT112: "uint112",
	UINT120: "uint120",
	UINT128: "uint128",
	UINT136: "uint136",
	UINT144: "uint144",
	UINT152: "uint152",
	UINT160: "uint160",
	UINT168: "uint168",
	UINT176: "uint176",
	UINT184: "uint184",
	UINT192: "uint192",
	UINT200: "uint200",
	UINT208: "uint208",
	UINT216: "uint216",
	UINT224: "uint224",
	UINT232: "uint232",
	UINT240: "uint240",
	UINT248: "uint248",
	UINT256: "uint256",
}

// String returns the string representation of a token.
func (tok Token) String() string {
	s := ""
	if 0 <= tok && tok < Token(len(tokens)) {
		s = tokens[tok]
	}
	if s == "" {
		s = "token(" + strconv.Itoa(int(tok)) + ")"
	}
	return s
}

var keywords map[string]Token

func init() {
	keywords = make(map[string]Token, keyword_end-(keyword_beg+1))
	for i := keyword_beg + 1; i < keyword_end; i++ {
		keywords[tokens[i]] = i
	}
}

// Lookup returns the token type for an identifier string. If the identifier
// is a keyword, the corresponding keyword token is returned. Otherwise, IDENT
// is returned.
func Lookup(ident string) Token {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}

// IsLiteral returns true if the token is a literal value.
func (tok Token) IsLiteral() bool {
	return literal_beg < tok && tok < literal_end
}

// IsOperator returns true if the token is an operator or delimiter.
func (tok Token) IsOperator() bool {
	return operator_beg < tok && tok < operator_end
}

// IsKeyword returns true if the token is a keyword.
func (tok Token) IsKeyword() bool {
	return keyword_beg < tok && tok < keyword_end
}
