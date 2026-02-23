package lexer

import (
	"fmt"
	"unicode"
	"unicode/utf8"
)

// Lexer tokenizes Solidity source code.
type Lexer struct {
	filename string
	src      []byte

	ch         rune // current character
	offset     int  // byte offset of ch
	readOffset int  // byte offset after ch
	line       int  // current line (1-based)
	column     int  // current column (1-based)

	errors []string
}

// New creates a new Lexer for the given source.
func New(filename string, src []byte) *Lexer {
	l := &Lexer{
		filename: filename,
		src:      src,
		line:     1,
		column:   0,
	}
	l.next() // initialize first character
	return l
}

// Errors returns all errors accumulated during lexing.
func (l *Lexer) Errors() []string {
	return l.errors
}

func (l *Lexer) error(pos Position, msg string) {
	l.errors = append(l.errors, fmt.Sprintf("%s: %s", pos, msg))
}

// next reads the next Unicode character into l.ch.
func (l *Lexer) next() {
	if l.readOffset < len(l.src) {
		if l.ch == '\n' {
			l.line++
			l.column = 0
		}
		r, w := utf8.DecodeRune(l.src[l.readOffset:])
		l.ch = r
		l.offset = l.readOffset
		l.readOffset += w
		l.column++
	} else {
		if l.offset != len(l.src) {
			l.column++
			l.offset = len(l.src)
		}
		l.ch = -1 // EOF sentinel
	}
}

// peek returns the next character without advancing.
func (l *Lexer) peek() rune {
	if l.readOffset < len(l.src) {
		r, _ := utf8.DecodeRune(l.src[l.readOffset:])
		return r
	}
	return -1
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\r' || l.ch == '\n' {
		l.next()
	}
}

func (l *Lexer) pos() Position {
	return Position{
		Filename: l.filename,
		Offset:   l.offset,
		Line:     l.line,
		Column:   l.column,
	}
}

func isLetter(ch rune) bool {
	return ch == '_' || ch == '$' || unicode.IsLetter(ch)
}

func isDigit(ch rune) bool {
	return '0' <= ch && ch <= '9'
}

func isHexDigit(ch rune) bool {
	return isDigit(ch) || ('a' <= ch && ch <= 'f') || ('A' <= ch && ch <= 'F')
}

// switch2 returns tok1 if the next char is not '=', else tok2.
func (l *Lexer) switch2(tok1, tok2 Token) Token {
	if l.ch == '=' {
		l.next()
		return tok2
	}
	return tok1
}

// scanIdentifierOrKeyword reads an identifier or keyword.
func (l *Lexer) scanIdentifierOrKeyword() (Token, string) {
	startOffset := l.offset
	for isLetter(l.ch) || isDigit(l.ch) {
		l.next()
	}
	lit := string(l.src[startOffset:l.offset])

	// Check for hex string literal: hex"..." or hex'...'
	if lit == "hex" && (l.ch == '"' || l.ch == '\'') {
		return l.scanHexString(startOffset)
	}

	return Lookup(lit), lit
}

// scanHexString scans a hex string literal (hex"..." or hex'...').
// Called when l.ch is the opening quote character.
func (l *Lexer) scanHexString(hexStartOffset int) (Token, string) {
	quote := l.ch
	l.next() // consume opening quote

	for l.ch != quote {
		if l.ch == -1 || l.ch == '\n' {
			l.error(l.pos(), "unterminated hex string literal")
			return ILLEGAL, string(l.src[hexStartOffset:l.offset])
		}
		if !isHexDigit(l.ch) && l.ch != '_' {
			l.error(l.pos(), fmt.Sprintf("invalid character %q in hex string literal", l.ch))
		}
		l.next()
	}
	l.next() // consume closing quote
	return HEX_STRING_LIT, string(l.src[hexStartOffset:l.offset])
}

// scanNumber reads a decimal or hex number literal.
func (l *Lexer) scanNumber() (Token, string) {
	startOffset := l.offset
	tok := INT_LIT

	if l.ch == '0' && (l.peek() == 'x' || l.peek() == 'X') {
		// Hex literal
		tok = HEX_LIT
		l.next() // consume '0'
		l.next() // consume 'x'
		if !isHexDigit(l.ch) {
			l.error(l.pos(), "hexadecimal literal has no digits")
			return ILLEGAL, string(l.src[startOffset:l.offset])
		}
		for isHexDigit(l.ch) || l.ch == '_' {
			l.next()
		}
	} else {
		// Decimal literal
		for isDigit(l.ch) || l.ch == '_' {
			l.next()
		}
	}

	return tok, string(l.src[startOffset:l.offset])
}

// scanStringBody reads a string literal body after the opening quote has been consumed.
// quoteOffset is the byte offset of the opening quote character.
func (l *Lexer) scanStringBody(quote rune, quoteOffset int) (Token, string) {
	for l.ch != quote {
		if l.ch == -1 || l.ch == '\n' {
			l.error(l.pos(), "unterminated string literal")
			return ILLEGAL, string(l.src[quoteOffset:l.offset])
		}
		if l.ch == '\\' {
			l.next() // consume backslash
			switch l.ch {
			case 'n', 't', 'r', '\\', '\'', '"', '0':
				l.next()
			case 'x':
				l.next()
				for i := 0; i < 2; i++ {
					if !isHexDigit(l.ch) {
						l.error(l.pos(), "invalid hex escape sequence")
						break
					}
					l.next()
				}
			case 'u':
				l.next()
				for i := 0; i < 4; i++ {
					if !isHexDigit(l.ch) {
						l.error(l.pos(), "invalid unicode escape sequence")
						break
					}
					l.next()
				}
			default:
				l.error(l.pos(), fmt.Sprintf("unknown escape sequence '\\%c'", l.ch))
				l.next()
			}
		} else {
			l.next()
		}
	}
	l.next() // consume closing quote
	return STRING_LIT, string(l.src[quoteOffset:l.offset])
}

// scanSingleLineComment reads a // comment until end of line.
// startOffset should be the byte offset of the first '/' character.
func (l *Lexer) scanSingleLineComment(startOffset int) string {
	for l.ch != '\n' && l.ch != -1 {
		l.next()
	}
	return string(l.src[startOffset:l.offset])
}

// scanMultiLineComment reads a /* ... */ comment.
// startOffset should be the byte offset of the first '/' character.
func (l *Lexer) scanMultiLineComment(startOffset int) (string, bool) {
	for {
		if l.ch == -1 {
			return string(l.src[startOffset:l.offset]), false
		}
		if l.ch == '*' && l.peek() == '/' {
			l.next() // consume '*'
			l.next() // consume '/'
			return string(l.src[startOffset:l.offset]), true
		}
		l.next()
	}
}

// NextToken returns the next token from the source.
func (l *Lexer) NextToken() TokenInfo {
	l.skipWhitespace()

	p := l.pos()

	if l.ch == -1 {
		return TokenInfo{Type: EOF, Literal: "", Pos: p}
	}

	var tok Token
	var lit string

	switch {
	case isLetter(l.ch):
		tok, lit = l.scanIdentifierOrKeyword()
		return TokenInfo{Type: tok, Literal: lit, Pos: p}

	case isDigit(l.ch):
		tok, lit = l.scanNumber()
		return TokenInfo{Type: tok, Literal: lit, Pos: p}

	default:
		ch := l.ch
		l.next()

		switch ch {
		case '"':
			tok, lit = l.scanStringBody('"', p.Offset)
			return TokenInfo{Type: tok, Literal: lit, Pos: p}

		case '\'':
			tok, lit = l.scanStringBody('\'', p.Offset)
			return TokenInfo{Type: tok, Literal: lit, Pos: p}

		case '+':
			if l.ch == '+' {
				l.next()
				return TokenInfo{Type: INC, Literal: "++", Pos: p}
			}
			if l.ch == '=' {
				l.next()
				return TokenInfo{Type: ADD_ASSIGN, Literal: "+=", Pos: p}
			}
			return TokenInfo{Type: ADD, Literal: "+", Pos: p}

		case '-':
			if l.ch == '-' {
				l.next()
				return TokenInfo{Type: DEC, Literal: "--", Pos: p}
			}
			if l.ch == '=' {
				l.next()
				return TokenInfo{Type: SUB_ASSIGN, Literal: "-=", Pos: p}
			}
			return TokenInfo{Type: SUB, Literal: "-", Pos: p}

		case '*':
			if l.ch == '*' {
				l.next()
				return TokenInfo{Type: EXP, Literal: "**", Pos: p}
			}
			if l.ch == '=' {
				l.next()
				return TokenInfo{Type: MUL_ASSIGN, Literal: "*=", Pos: p}
			}
			return TokenInfo{Type: MUL, Literal: "*", Pos: p}

		case '/':
			if l.ch == '/' {
				l.next()
				lit = l.scanSingleLineComment(p.Offset)
				return TokenInfo{Type: COMMENT, Literal: lit, Pos: p}
			}
			if l.ch == '*' {
				l.next()
				lit, ok := l.scanMultiLineComment(p.Offset)
				if !ok {
					l.error(p, "unterminated multi-line comment")
				}
				return TokenInfo{Type: COMMENT, Literal: lit, Pos: p}
			}
			if l.ch == '=' {
				l.next()
				return TokenInfo{Type: QUO_ASSIGN, Literal: "/=", Pos: p}
			}
			return TokenInfo{Type: QUO, Literal: "/", Pos: p}

		case '%':
			tok = l.switch2(REM, REM_ASSIGN)
			if tok == REM_ASSIGN {
				return TokenInfo{Type: tok, Literal: "%=", Pos: p}
			}
			return TokenInfo{Type: REM, Literal: "%", Pos: p}

		case '=':
			if l.ch == '>' {
				l.next()
				return TokenInfo{Type: ARROW, Literal: "=>", Pos: p}
			}
			if l.ch == '=' {
				l.next()
				return TokenInfo{Type: EQL, Literal: "==", Pos: p}
			}
			return TokenInfo{Type: ASSIGN, Literal: "=", Pos: p}

		case '!':
			if l.ch == '=' {
				l.next()
				return TokenInfo{Type: NEQ, Literal: "!=", Pos: p}
			}
			return TokenInfo{Type: NOT, Literal: "!", Pos: p}

		case '<':
			if l.ch == '<' {
				l.next()
				if l.ch == '=' {
					l.next()
					return TokenInfo{Type: SHL_ASSIGN, Literal: "<<=", Pos: p}
				}
				return TokenInfo{Type: SHL, Literal: "<<", Pos: p}
			}
			if l.ch == '=' {
				l.next()
				return TokenInfo{Type: LEQ, Literal: "<=", Pos: p}
			}
			return TokenInfo{Type: LSS, Literal: "<", Pos: p}

		case '>':
			if l.ch == '>' {
				l.next()
				if l.ch == '=' {
					l.next()
					return TokenInfo{Type: SHR_ASSIGN, Literal: ">>=", Pos: p}
				}
				return TokenInfo{Type: SHR, Literal: ">>", Pos: p}
			}
			if l.ch == '=' {
				l.next()
				return TokenInfo{Type: GEQ, Literal: ">=", Pos: p}
			}
			return TokenInfo{Type: GTR, Literal: ">", Pos: p}

		case '&':
			if l.ch == '&' {
				l.next()
				return TokenInfo{Type: LAND, Literal: "&&", Pos: p}
			}
			if l.ch == '=' {
				l.next()
				return TokenInfo{Type: AND_ASSIGN, Literal: "&=", Pos: p}
			}
			return TokenInfo{Type: AND, Literal: "&", Pos: p}

		case '|':
			if l.ch == '|' {
				l.next()
				return TokenInfo{Type: LOR, Literal: "||", Pos: p}
			}
			if l.ch == '=' {
				l.next()
				return TokenInfo{Type: OR_ASSIGN, Literal: "|=", Pos: p}
			}
			return TokenInfo{Type: OR, Literal: "|", Pos: p}

		case '^':
			if l.ch == '=' {
				l.next()
				return TokenInfo{Type: XOR_ASSIGN, Literal: "^=", Pos: p}
			}
			return TokenInfo{Type: XOR, Literal: "^", Pos: p}

		case '~':
			return TokenInfo{Type: TILDE, Literal: "~", Pos: p}

		case '(':
			return TokenInfo{Type: LPAREN, Literal: "(", Pos: p}
		case ')':
			return TokenInfo{Type: RPAREN, Literal: ")", Pos: p}
		case '{':
			return TokenInfo{Type: LBRACE, Literal: "{", Pos: p}
		case '}':
			return TokenInfo{Type: RBRACE, Literal: "}", Pos: p}
		case '[':
			return TokenInfo{Type: LBRACKET, Literal: "[", Pos: p}
		case ']':
			return TokenInfo{Type: RBRACKET, Literal: "]", Pos: p}
		case ';':
			return TokenInfo{Type: SEMICOLON, Literal: ";", Pos: p}
		case ',':
			return TokenInfo{Type: COMMA, Literal: ",", Pos: p}
		case '.':
			return TokenInfo{Type: PERIOD, Literal: ".", Pos: p}
		case '?':
			return TokenInfo{Type: QUESTION, Literal: "?", Pos: p}
		case ':':
			return TokenInfo{Type: COLON, Literal: ":", Pos: p}

		default:
			l.error(p, fmt.Sprintf("illegal character %q", ch))
			return TokenInfo{Type: ILLEGAL, Literal: string(ch), Pos: p}
		}
	}
}

// Tokenize returns all tokens from the source, skipping comments.
func Tokenize(filename string, src []byte) ([]TokenInfo, []string) {
	l := New(filename, src)
	var tokens []TokenInfo
	for {
		tok := l.NextToken()
		if tok.Type == EOF {
			tokens = append(tokens, tok)
			break
		}
		if tok.Type != COMMENT {
			tokens = append(tokens, tok)
		}
	}
	return tokens, l.Errors()
}

// TokenizeWithComments returns all tokens from the source, including comments.
func TokenizeWithComments(filename string, src []byte) ([]TokenInfo, []string) {
	l := New(filename, src)
	var tokens []TokenInfo
	for {
		tok := l.NextToken()
		tokens = append(tokens, tok)
		if tok.Type == EOF {
			break
		}
	}
	return tokens, l.Errors()
}
