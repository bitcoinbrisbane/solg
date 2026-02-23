package lexer

import "fmt"

// Position describes a source position in terms of file, line, and column.
type Position struct {
	Filename string
	Offset   int
	Line     int
	Column   int
}

// String returns a string of the form "file:line:col".
func (p Position) String() string {
	s := p.Filename
	if s == "" {
		s = "<input>"
	}
	return fmt.Sprintf("%s:%d:%d", s, p.Line, p.Column)
}

// TokenInfo holds a token together with its literal text and source position.
type TokenInfo struct {
	Type    Token
	Literal string
	Pos     Position
}
