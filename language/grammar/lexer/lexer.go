package lexer

import (
	"slices"
	"strings"

	"github.com/voidwyrm-2/exiom/language/grammar/lexer/tokens"
)

func isSpace(ch byte) bool {
	switch ch {
	case '\t', '\n', '\v', '\f', '\r', ' ':
		return true
	default:
		return false
	}
}

func isNum(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func isIdent(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || isNum(ch)
}

type Lexer struct {
	file, text, line string
	idx, ln, col     int
}

func New(file, text string) Lexer {
	return Lexer{
		file: file,
		text: text,
		idx:  0,
		ln:   1,
		col:  1,
	}
}

func (l *Lexer) getLine() {
	if l.idx >= len(l.text) {
		return
	}

	if i := slices.Index([]byte(l.text[l.idx:]), '\n'); i == -1 {
		l.line = l.text[l.idx:]
	} else {
		l.line = l.text[l.idx : l.idx+i]
	}
}

func (l *Lexer) adv() {
	l.idx++
	l.col++

	if l.idx < len(l.text) && l.text[l.idx] == '\n' {
		l.idx++
		l.getLine()
		l.idx--

		l.ln++
		l.col = 0
	}
}

func (l *Lexer) collectString() (tokens.Token, error) {
	startln := l.ln
	startcol := l.col
	sb := strings.Builder{}

	l.adv()

	for ; l.idx < len(l.text) && l.text[l.idx] != '\n'; l.adv() {
		switch ch := l.text[l.idx]; ch {
		case '\\':
			{
				l.adv()

				if l.idx >= len(l.text) {
					break
				}

				ch := l.text[l.idx]

				switch ch {
				case '\\', '\'', '"':
					sb.WriteByte(ch)
				case 'n':
					sb.WriteByte('\n')
				case 'r':
					sb.WriteByte('\r')
				case 'v':
					sb.WriteByte('\v')
				case 'a':
					sb.WriteByte(7)
				default:
					{
						tok := tokens.New(tokens.String, l.file, l.line, string(ch), l.ln, l.col, 1)
						return tokens.Token{}, tok.Errf("Invalid escape character")
					}
				}
			}
		case '"':
			goto brk
		default:
			sb.WriteByte(ch)
		}

		continue

	brk:
		break
	}

	if l.idx >= len(l.text) || l.text[l.idx] != '"' {
		tok := tokens.New(tokens.String, l.file, l.line, sb.String(), startln, startcol, 1)
		return tokens.Token{}, tok.Errf("Unterminated string literal")
	}

	l.adv()

	return tokens.New(tokens.String, l.file, l.line, sb.String(), startln, startcol, sb.Len()+2), nil
}

func (l *Lexer) collectNum(neg bool) tokens.Token {
	startidx := l.idx
	startln := l.ln
	startcol := l.col

	if neg {
		l.adv()
	}

	for l.idx < len(l.text) && isNum(l.text[l.idx]) {
		l.adv()
	}

	str := l.text[startidx:l.idx]

	return tokens.New(tokens.Int, l.file, l.line, str, startln, startcol, len(str))
}

func (l *Lexer) collectIdent(tt tokens.TokenType) tokens.Token {
	if tt != tokens.Ident {
		l.adv()
	}

	startidx := l.idx
	startln := l.ln
	startcol := l.col

	for l.idx < len(l.text) && isIdent(l.text[l.idx]) {
		l.adv()
	}

	str := l.text[startidx:l.idx]

	if tt == tokens.Ident {
		switch str {
		case "COPY", "ADDI", "SUBI", "MULI",
			"DIVI", "MODI", "SWIZ", "MARK",
			"JUMP", "TJMP", "FJMP", "TEST",
			"REPL", "HALT", "KILL", "LINK",
			"HOST", "MODE", "VOID", "MAKE",
			"GRAB", "FILE", "SEEK", "DROP",
			"WIPE", "NOTE", "NOOP", "RAND":
			tt = tokens.Instruction
		case "X", "T", "F", "M":
			tt = tokens.Register
		}
	}

	return tokens.New(tt, l.file, l.line, str, startln, startcol, len(str))
}

func (l *Lexer) Lex() ([]tokens.Token, error) {
	l.getLine()

	toks := []tokens.Token{}

	for l.idx < len(l.text) {
		ch := l.text[l.idx]

		if isSpace(ch) {
			l.adv()
		} else if ch == ';' {
			startidx := l.idx
			startln := l.ln
			startcol := l.col

			for l.idx < len(l.text) && l.text[l.idx] != '\n' {
				l.adv()
			}

			str := l.text[startidx+1 : l.idx]

			toks = append(toks, tokens.New(tokens.Comment, l.file, l.line, str, startln, startcol, len(str)))
		} else if ch == '=' || ch == '<' || ch == '>' {
			tt := tokens.Equal

			switch ch {
			case '<':
				tt = tokens.LessThan
			case '>':
				tt = tokens.GreaterThan
			}

			toks = append(toks, tokens.New(tt, l.file, l.line, string(ch), l.ln, l.col, 1))
			l.adv()
		} else if ch == '"' {
			tok, err := l.collectString()
			if err != nil {
				return nil, err
			}

			toks = append(toks, tok)
		} else if ch == '#' && l.idx+1 < len(l.text) && isIdent(l.text[l.idx+1]) {
			toks = append(toks, l.collectIdent(tokens.HardwareRegister))
		} else if ch == '-' && l.idx+1 < len(l.text) && isNum(l.text[l.idx+1]) {
			toks = append(toks, l.collectNum(true))
		} else if isNum(ch) {
			toks = append(toks, l.collectNum(false))
		} else if isIdent(ch) {
			toks = append(toks, l.collectIdent(tokens.Ident))
		} else {
			tok := tokens.New(tokens.Comment, l.file, l.line, string(ch), l.ln, l.col, 1)
			return nil, tok.Errf("Illegal character '%c'", ch)
		}
	}

	return toks, nil
}
