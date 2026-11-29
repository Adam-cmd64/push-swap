// Package parser lit et valide les arguments reçus par push-swap et checker.
//
// Les arguments peuvent arriver en une seule chaîne ("2 1 3") ou en plusieurs
// arguments (2 1 3) : dans les deux cas on découpe sur les espaces.
// Un argument qui n'est pas un entier, ou un doublon, rend l'entrée invalide
// (export corrompu ou falsifié dans le contexte forensique).
package parser

import (
	"errors"
	"strconv"
	"strings"
)

// ErrInvalid est renvoyée pour toute entrée invalide.
var ErrInvalid = errors.New("Error")

// ParseArgs transforme les arguments en liste d'entiers.
// Le premier entier correspond au sommet de la pile a.
func ParseArgs(args []string) ([]int, error) {
	var numbers []int
	seen := make(map[int]bool)

	for _, arg := range args {
		fields := strings.Fields(arg)
		// Un argument vide ou composé uniquement d'espaces est invalide.
		if len(fields) == 0 {
			return nil, ErrInvalid
		}
		for _, field := range fields {
			n, err := strconv.Atoi(field)
			if err != nil {
				return nil, ErrInvalid
			}
			if seen[n] {
				return nil, ErrInvalid
			}
			seen[n] = true
			numbers = append(numbers, n)
		}
	}
	return numbers, nil
}
