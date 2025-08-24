package parser

import (
	"fmt"
	"strings"

	"github.com/voidwyrm-2/exiom/language/grammar/lexer/tokens"
)

type NodeType uint8

const (
	Instruction NodeType = iota
)

type Node interface {
	Type() NodeType
	Anchor() *tokens.Token
	fmt.Stringer
}

type InstructionNode struct {
	Name tokens.Token
	Args []tokens.Token
}

func (n InstructionNode) Type() NodeType {
	return Instruction
}

func (n InstructionNode) Anchor() *tokens.Token {
	return &n.Name
}

func (n InstructionNode) String() string {
	args := make([]string, 0, len(n.Args))

	for _, arg := range n.Args {
		args = append(args, arg.String())
	}

	return fmt.Sprintf("(Name: %s, Args: [%s])", n.Name, strings.Join(args, ", "))
}
