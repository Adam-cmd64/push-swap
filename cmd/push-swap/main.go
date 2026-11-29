// push-swap affiche la liste d'instructions qui trie les entiers reçus.
package main

import (
	"bufio"
	"fmt"
	"os"

	"push-swap/internal/parser"
	"push-swap/internal/solver"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		return
	}

	numbers, err := parser.ParseArgs(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error")
		os.Exit(1)
	}

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	for _, op := range solver.Solve(numbers) {
		fmt.Fprintln(out, op)
	}
}
