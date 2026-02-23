package lexer

import (
	"testing"
)

func TestSingleOperatorsAndPunctuation(t *testing.T) {
	tests := []struct {
		input string
		tok   Token
		lit   string
	}{
		{"+", ADD, "+"},
		{"-", SUB, "-"},
		{"*", MUL, "*"},
		{"/", QUO, "/"},
		{"%", REM, "%"},
		{"**", EXP, "**"},
		{"==", EQL, "=="},
		{"!=", NEQ, "!="},
		{"<", LSS, "<"},
		{">", GTR, ">"},
		{"<=", LEQ, "<="},
		{">=", GEQ, ">="},
		{"&&", LAND, "&&"},
		{"||", LOR, "||"},
		{"!", NOT, "!"},
		{"&", AND, "&"},
		{"|", OR, "|"},
		{"^", XOR, "^"},
		{"~", TILDE, "~"},
		{"<<", SHL, "<<"},
		{">>", SHR, ">>"},
		{"=", ASSIGN, "="},
		{"+=", ADD_ASSIGN, "+="},
		{"-=", SUB_ASSIGN, "-="},
		{"*=", MUL_ASSIGN, "*="},
		{"/=", QUO_ASSIGN, "/="},
		{"%=", REM_ASSIGN, "%="},
		{"&=", AND_ASSIGN, "&="},
		{"|=", OR_ASSIGN, "|="},
		{"^=", XOR_ASSIGN, "^="},
		{"<<=", SHL_ASSIGN, "<<="},
		{">>=", SHR_ASSIGN, ">>="},
		{"++", INC, "++"},
		{"--", DEC, "--"},
		{"(", LPAREN, "("},
		{")", RPAREN, ")"},
		{"{", LBRACE, "{"},
		{"}", RBRACE, "}"},
		{"[", LBRACKET, "["},
		{"]", RBRACKET, "]"},
		{";", SEMICOLON, ";"},
		{",", COMMA, ","},
		{".", PERIOD, "."},
		{"=>", ARROW, "=>"},
		{"?", QUESTION, "?"},
		{":", COLON, ":"},
	}

	for _, tt := range tests {
		l := New("test", []byte(tt.input))
		tok := l.NextToken()
		if tok.Type != tt.tok {
			t.Errorf("input %q: expected token %s, got %s", tt.input, tt.tok, tok.Type)
		}
		if tok.Literal != tt.lit {
			t.Errorf("input %q: expected literal %q, got %q", tt.input, tt.lit, tok.Literal)
		}
	}
}

func TestKeywordsVsIdentifiers(t *testing.T) {
	keywords := []struct {
		input string
		tok   Token
	}{
		{"pragma", PRAGMA},
		{"solidity", SOLIDITY},
		{"import", IMPORT},
		{"as", AS},
		{"from", FROM},
		{"contract", CONTRACT},
		{"interface", INTERFACE},
		{"library", LIBRARY},
		{"is", IS},
		{"struct", STRUCT},
		{"enum", ENUM},
		{"function", FUNCTION},
		{"modifier", MODIFIER},
		{"constructor", CONSTRUCTOR},
		{"fallback", FALLBACK},
		{"receive", RECEIVE},
		{"event", EVENT},
		{"error", ERROR},
		{"emit", EMIT},
		{"revert", REVERT},
		{"mapping", MAPPING},
		{"returns", RETURNS},
		{"return", RETURN},
		{"if", IF},
		{"else", ELSE},
		{"for", FOR},
		{"while", WHILE},
		{"do", DO},
		{"break", BREAK},
		{"continue", CONTINUE},
		{"try", TRY},
		{"catch", CATCH},
		{"throw", THROW},
		{"new", NEW},
		{"delete", DELETE},
		{"using", USING},
		{"assembly", ASSEMBLY},
		{"type", TYPE},
		{"public", PUBLIC},
		{"private", PRIVATE},
		{"internal", INTERNAL},
		{"external", EXTERNAL},
		{"pure", PURE},
		{"view", VIEW},
		{"payable", PAYABLE},
		{"constant", CONSTANT},
		{"immutable", IMMUTABLE},
		{"memory", MEMORY},
		{"storage", STORAGE},
		{"calldata", CALLDATA},
		{"abstract", ABSTRACT},
		{"virtual", VIRTUAL},
		{"override", OVERRIDE},
		{"anonymous", ANONYMOUS},
		{"indexed", INDEXED},
		{"true", TRUE},
		{"false", FALSE},
		{"address", ADDRESS},
		{"bool", BOOL},
		{"string", STRING_TYPE},
		{"bytes", BYTES},
		{"bytes32", BYTES32},
		{"int", INT},
		{"int256", INT256},
		{"uint", UINT},
		{"uint256", UINT256},
		{"uint8", UINT8},
	}

	for _, tt := range keywords {
		l := New("test", []byte(tt.input))
		tok := l.NextToken()
		if tok.Type != tt.tok {
			t.Errorf("keyword %q: expected %s, got %s", tt.input, tt.tok, tok.Type)
		}
		if tok.Literal != tt.input {
			t.Errorf("keyword %q: expected literal %q, got %q", tt.input, tt.input, tok.Literal)
		}
	}

	// Non-keywords should be IDENT
	identifiers := []string{"myVar", "uint257", "bytes33", "int9", "foo", "_bar", "$baz", "contractName"}
	for _, id := range identifiers {
		l := New("test", []byte(id))
		tok := l.NextToken()
		if tok.Type != IDENT {
			t.Errorf("identifier %q: expected IDENT, got %s", id, tok.Type)
		}
		if tok.Literal != id {
			t.Errorf("identifier %q: expected literal %q, got %q", id, id, tok.Literal)
		}
	}
}

func TestNumericLiterals(t *testing.T) {
	tests := []struct {
		input string
		tok   Token
		lit   string
	}{
		{"0", INT_LIT, "0"},
		{"42", INT_LIT, "42"},
		{"1_000_000", INT_LIT, "1_000_000"},
		{"0xff", HEX_LIT, "0xff"},
		{"0xFF", HEX_LIT, "0xFF"},
		{"0x1234", HEX_LIT, "0x1234"},
		{"0xdead_beef", HEX_LIT, "0xdead_beef"},
		// Address-length hex
		{"0x5B38Da6a701c568545dCfcB03FcB875f56beddC4", HEX_LIT, "0x5B38Da6a701c568545dCfcB03FcB875f56beddC4"},
	}

	for _, tt := range tests {
		l := New("test", []byte(tt.input))
		tok := l.NextToken()
		if tok.Type != tt.tok {
			t.Errorf("input %q: expected token %s, got %s", tt.input, tt.tok, tok.Type)
		}
		if tok.Literal != tt.lit {
			t.Errorf("input %q: expected literal %q, got %q", tt.input, tt.lit, tok.Literal)
		}
	}
}

func TestStringLiterals(t *testing.T) {
	tests := []struct {
		input string
		tok   Token
		lit   string
	}{
		{`"hello"`, STRING_LIT, `"hello"`},
		{`'hello'`, STRING_LIT, `'hello'`},
		{`"hello\nworld"`, STRING_LIT, `"hello\nworld"`},
		{`"tab\there"`, STRING_LIT, `"tab\there"`},
		{`"escaped\\"`, STRING_LIT, `"escaped\\"`},
		{`"quote\""`, STRING_LIT, `"quote\""`},
		{`"\x41\x42"`, STRING_LIT, `"\x41\x42"`},
		{`"\u0041"`, STRING_LIT, `"\u0041"`},
		{`""`, STRING_LIT, `""`},
	}

	for _, tt := range tests {
		l := New("test", []byte(tt.input))
		tok := l.NextToken()
		if tok.Type != tt.tok {
			t.Errorf("input %q: expected token %s, got %s", tt.input, tt.tok, tok.Type)
		}
		if tok.Literal != tt.lit {
			t.Errorf("input %q: expected literal %q, got %q", tt.input, tt.lit, tok.Literal)
		}
	}
}

func TestHexStringLiterals(t *testing.T) {
	tests := []struct {
		input string
		tok   Token
		lit   string
	}{
		{`hex"001122"`, HEX_STRING_LIT, `hex"001122"`},
		{`hex'aabb'`, HEX_STRING_LIT, `hex'aabb'`},
		{`hex"AABB"`, HEX_STRING_LIT, `hex"AABB"`},
	}

	for _, tt := range tests {
		l := New("test", []byte(tt.input))
		tok := l.NextToken()
		if tok.Type != tt.tok {
			t.Errorf("input %q: expected token %s, got %s", tt.input, tt.tok, tok.Type)
		}
		if tok.Literal != tt.lit {
			t.Errorf("input %q: expected literal %q, got %q", tt.input, tt.lit, tok.Literal)
		}
	}
}

func TestComments(t *testing.T) {
	t.Run("single line comment", func(t *testing.T) {
		l := New("test", []byte("// this is a comment\n42"))
		tok := l.NextToken()
		if tok.Type != COMMENT {
			t.Errorf("expected COMMENT, got %s", tok.Type)
		}
		tok = l.NextToken()
		if tok.Type != INT_LIT || tok.Literal != "42" {
			t.Errorf("expected INT_LIT 42 after comment, got %s %q", tok.Type, tok.Literal)
		}
	})

	t.Run("multi line comment", func(t *testing.T) {
		l := New("test", []byte("/* comment */42"))
		tok := l.NextToken()
		if tok.Type != COMMENT {
			t.Errorf("expected COMMENT, got %s", tok.Type)
		}
		tok = l.NextToken()
		if tok.Type != INT_LIT || tok.Literal != "42" {
			t.Errorf("expected INT_LIT 42 after comment, got %s %q", tok.Type, tok.Literal)
		}
	})

	t.Run("Tokenize skips comments", func(t *testing.T) {
		tokens, errs := Tokenize("test", []byte("// comment\n42"))
		if len(errs) > 0 {
			t.Errorf("unexpected errors: %v", errs)
		}
		if len(tokens) != 2 { // INT_LIT + EOF
			t.Fatalf("expected 2 tokens, got %d", len(tokens))
		}
		if tokens[0].Type != INT_LIT {
			t.Errorf("expected INT_LIT, got %s", tokens[0].Type)
		}
	})

	t.Run("TokenizeWithComments includes comments", func(t *testing.T) {
		tokens, errs := TokenizeWithComments("test", []byte("// comment\n42"))
		if len(errs) > 0 {
			t.Errorf("unexpected errors: %v", errs)
		}
		if len(tokens) != 3 { // COMMENT + INT_LIT + EOF
			t.Fatalf("expected 3 tokens, got %d", len(tokens))
		}
		if tokens[0].Type != COMMENT {
			t.Errorf("expected COMMENT, got %s", tokens[0].Type)
		}
	})
}

func TestPositionTracking(t *testing.T) {
	src := "uint256 x;\nuint256 y;"
	l := New("test.sol", []byte(src))

	tests := []struct {
		tok  Token
		line int
		col  int
	}{
		{UINT256, 1, 1},
		{IDENT, 1, 9},
		{SEMICOLON, 1, 10},
		{UINT256, 2, 1},
		{IDENT, 2, 9},
		{SEMICOLON, 2, 10},
		{EOF, 2, 11},
	}

	for i, tt := range tests {
		tok := l.NextToken()
		if tok.Type != tt.tok {
			t.Errorf("token %d: expected %s, got %s", i, tt.tok, tok.Type)
		}
		if tok.Pos.Line != tt.line {
			t.Errorf("token %d (%s): expected line %d, got %d", i, tt.tok, tt.line, tok.Pos.Line)
		}
		if tok.Pos.Column != tt.col {
			t.Errorf("token %d (%s): expected col %d, got %d", i, tt.tok, tt.col, tok.Pos.Column)
		}
	}
}

func TestFullSimpleStorageContract(t *testing.T) {
	src := `// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract SimpleStorage {
    uint256 private storedData;

    event DataStored(uint256 indexed value);

    function set(uint256 x) public {
        storedData = x;
        emit DataStored(x);
    }

    function get() public view returns (uint256) {
        return storedData;
    }
}`

	tokens, errs := Tokenize("SimpleStorage.sol", []byte(src))
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	// Verify the token sequence (comment is skipped by Tokenize)
	expected := []Token{
		// pragma solidity ^0.8.0;
		PRAGMA, SOLIDITY, XOR, INT_LIT, PERIOD, INT_LIT, PERIOD, INT_LIT, SEMICOLON,
		// contract SimpleStorage {
		CONTRACT, IDENT, LBRACE,
		// uint256 private storedData;
		UINT256, PRIVATE, IDENT, SEMICOLON,
		// event DataStored(uint256 indexed value);
		EVENT, IDENT, LPAREN, UINT256, INDEXED, IDENT, RPAREN, SEMICOLON,
		// function set(uint256 x) public {
		FUNCTION, IDENT, LPAREN, UINT256, IDENT, RPAREN, PUBLIC, LBRACE,
		// storedData = x;
		IDENT, ASSIGN, IDENT, SEMICOLON,
		// emit DataStored(x);
		EMIT, IDENT, LPAREN, IDENT, RPAREN, SEMICOLON,
		// }
		RBRACE,
		// function get() public view returns (uint256) {
		FUNCTION, IDENT, LPAREN, RPAREN, PUBLIC, VIEW, RETURNS, LPAREN, UINT256, RPAREN, LBRACE,
		// return storedData;
		RETURN, IDENT, SEMICOLON,
		// }
		RBRACE,
		// }
		RBRACE,
		EOF,
	}

	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}

	for i, exp := range expected {
		if tokens[i].Type != exp {
			t.Errorf("token %d: expected %s, got %s (literal: %q)", i, exp, tokens[i].Type, tokens[i].Literal)
		}
	}
}

func TestErrorCases(t *testing.T) {
	t.Run("unterminated string", func(t *testing.T) {
		_, errs := Tokenize("test", []byte(`"hello`))
		if len(errs) == 0 {
			t.Error("expected error for unterminated string")
		}
	})

	t.Run("unterminated multi-line comment", func(t *testing.T) {
		_, errs := Tokenize("test", []byte("/* comment"))
		if len(errs) == 0 {
			t.Error("expected error for unterminated comment")
		}
	})

	t.Run("illegal character", func(t *testing.T) {
		tokens, errs := Tokenize("test", []byte("`"))
		if len(errs) == 0 {
			t.Error("expected error for illegal character")
		}
		if tokens[0].Type != ILLEGAL {
			t.Errorf("expected ILLEGAL token, got %s", tokens[0].Type)
		}
	})

	t.Run("hex literal no digits", func(t *testing.T) {
		_, errs := Tokenize("test", []byte("0x "))
		if len(errs) == 0 {
			t.Error("expected error for hex literal with no digits")
		}
	})
}

func TestEdgeCases(t *testing.T) {
	t.Run("empty input", func(t *testing.T) {
		tokens, errs := Tokenize("test", []byte(""))
		if len(errs) > 0 {
			t.Errorf("unexpected errors: %v", errs)
		}
		if len(tokens) != 1 || tokens[0].Type != EOF {
			t.Error("expected only EOF token")
		}
	})

	t.Run("whitespace only", func(t *testing.T) {
		tokens, errs := Tokenize("test", []byte("   \t\n\r\n  "))
		if len(errs) > 0 {
			t.Errorf("unexpected errors: %v", errs)
		}
		if len(tokens) != 1 || tokens[0].Type != EOF {
			t.Error("expected only EOF token")
		}
	})

	t.Run("** vs *", func(t *testing.T) {
		tokens, errs := Tokenize("test", []byte("** *"))
		if len(errs) > 0 {
			t.Errorf("unexpected errors: %v", errs)
		}
		if tokens[0].Type != EXP {
			t.Errorf("expected EXP, got %s", tokens[0].Type)
		}
		if tokens[1].Type != MUL {
			t.Errorf("expected MUL, got %s", tokens[1].Type)
		}
	})

	t.Run("=> vs >= vs > =", func(t *testing.T) {
		tokens, errs := Tokenize("test", []byte("=> >= > ="))
		if len(errs) > 0 {
			t.Errorf("unexpected errors: %v", errs)
		}
		expected := []Token{ARROW, GEQ, GTR, ASSIGN}
		for i, exp := range expected {
			if tokens[i].Type != exp {
				t.Errorf("token %d: expected %s, got %s", i, exp, tokens[i].Type)
			}
		}
	})

	t.Run("dollar sign in identifier", func(t *testing.T) {
		l := New("test", []byte("$myVar"))
		tok := l.NextToken()
		if tok.Type != IDENT || tok.Literal != "$myVar" {
			t.Errorf("expected IDENT $myVar, got %s %q", tok.Type, tok.Literal)
		}
	})
}

func TestTokenPredicates(t *testing.T) {
	if !IDENT.IsLiteral() {
		t.Error("IDENT should be a literal")
	}
	if !INT_LIT.IsLiteral() {
		t.Error("INT_LIT should be a literal")
	}
	if ADD.IsLiteral() {
		t.Error("ADD should not be a literal")
	}

	if !ADD.IsOperator() {
		t.Error("ADD should be an operator")
	}
	if !EQL.IsOperator() {
		t.Error("EQL should be an operator")
	}
	if IDENT.IsOperator() {
		t.Error("IDENT should not be an operator")
	}

	if !CONTRACT.IsKeyword() {
		t.Error("CONTRACT should be a keyword")
	}
	if !UINT256.IsKeyword() {
		t.Error("UINT256 should be a keyword")
	}
	if IDENT.IsKeyword() {
		t.Error("IDENT should not be a keyword")
	}
}

func TestTokenString(t *testing.T) {
	if ADD.String() != "+" {
		t.Errorf("expected +, got %s", ADD.String())
	}
	if CONTRACT.String() != "contract" {
		t.Errorf("expected contract, got %s", CONTRACT.String())
	}
	if EOF.String() != "EOF" {
		t.Errorf("expected EOF, got %s", EOF.String())
	}
}

func TestPositionString(t *testing.T) {
	p := Position{Filename: "test.sol", Line: 10, Column: 5}
	if p.String() != "test.sol:10:5" {
		t.Errorf("expected test.sol:10:5, got %s", p.String())
	}

	p2 := Position{Line: 1, Column: 1}
	if p2.String() != "<input>:1:1" {
		t.Errorf("expected <input>:1:1, got %s", p2.String())
	}
}

func TestLookup(t *testing.T) {
	if Lookup("contract") != CONTRACT {
		t.Error("Lookup(contract) should return CONTRACT")
	}
	if Lookup("myVar") != IDENT {
		t.Error("Lookup(myVar) should return IDENT")
	}
	if Lookup("uint256") != UINT256 {
		t.Error("Lookup(uint256) should return UINT256")
	}
}

func TestCommentLiteral(t *testing.T) {
	t.Run("single line comment content", func(t *testing.T) {
		l := New("test", []byte("// hello world"))
		tok := l.NextToken()
		if tok.Type != COMMENT {
			t.Fatalf("expected COMMENT, got %s", tok.Type)
		}
		if tok.Literal != "// hello world" {
			t.Errorf("expected literal %q, got %q", "// hello world", tok.Literal)
		}
	})

	t.Run("multi line comment content", func(t *testing.T) {
		l := New("test", []byte("/* hello\nworld */"))
		tok := l.NextToken()
		if tok.Type != COMMENT {
			t.Fatalf("expected COMMENT, got %s", tok.Type)
		}
		if tok.Literal != "/* hello\nworld */" {
			t.Errorf("expected literal %q, got %q", "/* hello\nworld */", tok.Literal)
		}
	})
}

func TestMappingExpression(t *testing.T) {
	src := "mapping(address => uint256)"
	tokens, errs := Tokenize("test", []byte(src))
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	expected := []Token{MAPPING, LPAREN, ADDRESS, ARROW, UINT256, RPAREN, EOF}
	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}
	for i, exp := range expected {
		if tokens[i].Type != exp {
			t.Errorf("token %d: expected %s, got %s", i, exp, tokens[i].Type)
		}
	}
}
