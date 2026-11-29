// checker lit des instructions sur l'entrée standard, les exécute sur la pile
// donnée en argument et affiche OK si la pile est triée, KO sinon.
package main

import (
	"bufio"
	"fmt"
	"os"

	"push-swap/internal/parser"
	"push-swap/internal/stack"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		return
	}

	numbers, err := parser.ParseArgs(args)
	if err != nil {
		exitError()
	}

	ops, err := readInstructions(bufio.NewScanner(os.Stdin))
	if err != nil {
		exitError()
	}

	s := stack.New(numbers)
	for _, op := range ops {
		_ = s.Exec(op)
	}

	if s.IsSorted() {
		fmt.Println("OK")
	} else {
		fmt.Println("KO")
	}
}

// readInstructions lit une instruction par ligne. Les lignes vides sont
// ignorées (ex : le "\n" final ajouté par echo), toute autre ligne doit
// être une instruction exacte, sans espace autour.
func readInstructions(sc *bufio.Scanner) ([]string, error) {
	var ops []string
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		if !stack.IsValidOp(line) {
			return nil, fmt.Errorf("instruction invalide : %q", line)
		}
		ops = append(ops, line)
	}
	return ops, sc.Err()
}

func exitError() {
	fmt.Fprintln(os.Stderr, "Error")
	os.Exit(1)
}
