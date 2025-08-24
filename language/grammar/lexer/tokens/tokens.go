package tokens

import (
	"errors"
	"fmt"
	"strings"
)

const FORMAT_ERROR_MESSAGES_LIKE_EXAPUNKS = true

type TokenType uint8

const (
	Comment TokenType = iota
	Int
	String
	Instruction
	Register
	HardwareRegister
	Ident
	Equal
	LessThan
	GreaterThan
)

func (tt TokenType) String() string {
	switch tt {
	case Comment:
		return "Comment"
	case Int:
		return "Int"
	case String:
		return "String"
	case Instruction:
		return "Instruction"
	case Register:
		return "Register"
	case HardwareRegister:
		return "HardwareRegister"
	case Ident:
		return "Ident"
	case Equal:
		return "Equal"
	case LessThan:
		return "LessThan"
	case GreaterThan:
		return "GreaterThan"
	default:
		panic("invalid TokenType")
	}
}

type Token struct {
	typ             TokenType
	file, line, lit string
	ln, col, length int
}

func New(typ TokenType, file, line, lit string, ln, col, length int) Token {
	return Token{
		typ:    typ,
		file:   file,
		line:   line,
		lit:    lit,
		col:    col,
		ln:     ln,
		length: length,
	}
}

func (t Token) Errf(str string, a ...any) error {
	sb := &strings.Builder{}

	if FORMAT_ERROR_MESSAGES_LIKE_EXAPUNKS {
		sb.WriteString(strings.ToUpper(fmt.Sprintf(str, a...)))
	} else {
		fmt.Fprintf(sb, str, a...)
	}

	fmt.Fprintf(sb, "\n%s:%d:%d\n", t.file, t.ln, t.col)

	sb.WriteString(t.line)
	sb.WriteByte('\n')

	for i := 0; i < t.col-1; i++ {
		sb.WriteByte(' ')
	}

	sb.WriteByte('^')

	for i := 1; i < len(t.line) && i < t.length; i++ {
		sb.WriteByte('~')
	}

	return errors.New(sb.String())
}

func (t Token) Type() TokenType {
	return t.typ
}

func (t Token) Lit() string {
	return t.lit
}

func (t Token) Ln() int {
	return t.ln
}

func (t Token) Final() Token {
	t.col += t.length + 1
	t.line += "  "
	t.length = 1

	return t
}

func (t Token) Error(err error) error {
	return t.Errf("%s", err.Error())
}

func (t Token) String() string {
	return fmt.Sprintf("<%s, '%s', %d, %d, %d, '%s'>", t.typ, t.lit, t.ln, t.col, t.length, t.file)
}
