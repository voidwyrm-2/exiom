package main

import (
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/voidwyrm-2/exiom/language/grammar/lexer"
	"github.com/voidwyrm-2/exiom/language/grammar/parser"
)

func applyJobs[I, O any](items []I, job func(int, I) (O, error)) ([]O, error) {
	outItems := make([]O, len(items))
	mu := sync.Mutex{}
	errch := make(chan error, 1)

	for i, item := range items {
		go func() {
			out, err := job(i, item)
			if err != nil {
				errch <- err
				return
			}

			mu.Lock()
			defer mu.Unlock()

			outItems[i] = out

			if i == len(items)-1 {
				errch <- nil
			}
		}()
	}

	return outItems, <-errch
}

//go:embed version.txt
var version string

func _main() error {
	showVersion := flag.Bool("v", false, "Print the current Exiom version.")
	showMeta := flag.Int("m", 0, "Show the tokens and nodes generated from a certain file.")

	flag.Parse()

	if *showVersion {
		fmt.Println(strings.TrimSpace(version))
		return nil
	}

	args := flag.Args()

	if len(args) == 0 {
		return errors.New("No input files")
	}

	nodes, err := applyJobs(args, func(idx int, file string) ([]parser.Node, error) {
		content, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}

		l := lexer.New(file, string(content))

		tokens, err := l.Lex()
		if err != nil {
			return nil, err
		}

		if *showMeta == idx {
			for _, tok := range tokens {
				fmt.Println(tok)
			}
		}

		p := parser.New(tokens)

		nodes, err := p.Parse()
		if err != nil {
			return nil, err
		}

		if *showMeta == idx {
			fmt.Print("\n")

			for _, node := range nodes {
				fmt.Println(node)
			}
		}

		return nodes, nil
	})
	if err != nil {
		return err
	}

	_ = nodes

	return nil
}

func main() {
	if err := _main(); err != nil {
		os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
}
