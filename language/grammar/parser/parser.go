package parser

import (
	"fmt"
	"strings"

	"github.com/voidwyrm-2/exiom/language/grammar/lexer/tokens"
)

type insArg uint8

const (
	argInt insArg = 1 << iota
	argIdent
	argRegister
	argOperator
)

func (ia insArg) check(tt tokens.TokenType) (cond bool) {
	if ia&argInt != 0 {
		cond = cond || tt == tokens.Int
	}

	if ia&argIdent != 0 {
		cond = cond || tt == tokens.Ident
	}

	if ia&argRegister != 0 {
		cond = cond || tt == tokens.Register || tt == tokens.HardwareRegister
	}

	if ia&argOperator != 0 {
		cond = cond || tt == tokens.Equal || tt == tokens.LessThan || tt == tokens.GreaterThan
	}

	return
}

func (ia insArg) String() string {
	items := []string{}

	if ia&argInt != 0 {
		items = append(items, "number")
	}

	if ia&argIdent != 0 {
		items = append(items, "label")
	}

	if ia&argRegister != 0 {
		items = append(items, "register")
	}

	if ia&argOperator != 0 {
		items = append(items, "comparison operator")
	}

	if len(items) == 1 {
		return items[len(items)-1]
	}

	return fmt.Sprintf("%s or %s", strings.Join(items[:len(items)-1], ", "), items[len(items)-1])
}

var instructions = map[string][]insArg{
	"COPY": {argInt | argRegister, argRegister},
	"ADDI": {argInt | argRegister, argInt | argRegister, argRegister},
	"SUBI": {argInt | argRegister, argInt | argRegister, argRegister},
	"MULI": {argInt | argRegister, argInt | argRegister, argRegister},
	"DIVI": {argInt | argRegister, argInt | argRegister, argRegister},
	"MODI": {argInt | argRegister, argInt | argRegister, argRegister},
	"SWIZ": {argInt | argRegister, argInt | argRegister, argRegister},
	"MARK": {argIdent},
	"JUMP": {argIdent},
	"TJMP": {argIdent},
	"FJMP": {argIdent},
	//"TEST": {},
	"REPL": {argIdent},
	"HALT": {},
	"KILL": {},
	"LINK": {argInt | argRegister},
	"HOST": {argRegister},
	"MODE": {},
	"VOID": {argRegister},
	"MAKE": {},
	"GRAB": {argInt | argRegister},
	"FILE": {argRegister},
	"SEEK": {argInt | argRegister},
	"DROP": {},
	"WIPE": {},
	//"NOTE": {},
	"NOOP": {},
	"RAND": {argInt | argRegister, argInt | argRegister, argRegister},
}

func separateTokens(toks []tokens.Token) [][]tokens.Token {
	lines := [][]tokens.Token{{}}
	ln := 1

	for _, tok := range toks {
		if tok.Ln() > ln && len(lines[len(lines)-1]) > 0 {
			ln = tok.Ln()
			lines = append(lines, []tokens.Token{})
		}

		if len(lines[len(lines)-1]) > 0 && tok.Type() == tokens.Comment {
			continue
		}

		lines[len(lines)-1] = append(lines[len(lines)-1], tok)
	}

	return lines
}

type Parser struct {
	toks [][]tokens.Token
	idx  int
}

func New(tokens []tokens.Token) Parser {
	return Parser{
		toks: separateTokens(tokens),
	}
}

func (p *Parser) peek(idx int) *tokens.Token {
	if idx < len(p.toks[p.idx]) {
		return &p.toks[p.idx][idx]
	}

	return nil
}

func (p *Parser) expect(idx int, arg insArg) error {
	line := p.toks[p.idx]

	if idx >= len(line) {
		return line[len(line)-1].Final().Errf("Expected %s", arg)
	}

	if !arg.check(line[idx].Type()) {
		return line[idx].Errf("Expected %s", arg)
	}

	return nil
}

func (p *Parser) parseInstruction() (Node, error) {
	line := p.toks[p.idx]
	first := line[0]
	last := line[len(line)-1]

	if first.Lit() == "TEST" {
		if len(line) < 2 {
			return nil, last.Final().Errf("Expected condition")
		} else if !(argInt | argRegister | argIdent).check(line[1].Type()) {
			return nil, last.Errf("Expected condition")
		}

		if tok := line[1]; argIdent.check(tok.Type()) {
			if tok.Lit() != "EOF" && tok.Lit() != "MRD" {
				return nil, line[1].Errf("Expected %s", argInt|argRegister)
			}

			p.idx++
			return InstructionNode{Name: first, Args: line[1:]}, nil
		}

		if len(line) < 3 {
			return nil, last.Final().Errf("Expected comparison operator")
		} else if !argOperator.check(line[2].Type()) {
			return nil, last.Errf("Expected comparison operator")
		}

		err := p.expect(3, argInt|argRegister)
		if err != nil {
			return nil, err
		}

		p.idx++
		return InstructionNode{Name: first, Args: line[1:]}, nil
	}

	args, ok := instructions[first.Lit()]
	if !ok {
		panic("Instruction '" + first.Lit() + "' is not registered")
	}

	if len(args) > len(line)-1 {
		return nil, last.Errf("Not enough operands")
	} else if len(args) < len(line)-1 {
		return nil, line[len(args)].Errf("Too many operands")
	}

	for i, arg := range args {
		err := p.expect(i+1, arg)
		if err != nil {
			return nil, err
		}
	}

	p.idx++

	return InstructionNode{Name: first, Args: line[1:]}, nil
}

func (p *Parser) Parse() ([]Node, error) {
	nodes := []Node{}

	for p.idx < len(p.toks) {
		line := p.toks[p.idx]

		first := line[0]

		switch first.Type() {
		case tokens.Comment:
			p.idx++
		case tokens.Instruction:
			if first.Lit() == "NOTE" {
				p.idx++
				continue

			}

			node, err := p.parseInstruction()
			if err != nil {
				return nil, err
			}

			nodes = append(nodes, node)
		default:
			return nil, first.Errf("Unexpected token")
		}
	}

	return nodes, nil
}
