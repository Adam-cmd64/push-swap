// Package stack contient les deux piles a et b et les 11 instructions.
//
// Chaque pile est un slice : l'index 0 est le sommet de la pile.
package stack

import "fmt"

// Stacks regroupe les piles a et b.
type Stacks struct {
	A []int
	B []int
}

// New crée les piles avec les valeurs dans a (la première valeur au sommet).
func New(values []int) *Stacks {
	a := make([]int, len(values))
	copy(a, values)
	return &Stacks{A: a, B: []int{}}
}

// Liste des instructions valides.
var validOps = map[string]bool{
	"pa": true, "pb": true,
	"sa": true, "sb": true, "ss": true,
	"ra": true, "rb": true, "rr": true,
	"rra": true, "rrb": true, "rrr": true,
}

// IsValidOp indique si op est une instruction connue.
func IsValidOp(op string) bool {
	return validOps[op]
}

// Exec exécute une instruction. Une instruction inconnue renvoie une erreur.
// Une instruction impossible (ex : pa avec b vide) ne fait rien.
func (s *Stacks) Exec(op string) error {
	switch op {
	case "pa":
		s.B, s.A = push(s.B, s.A)
	case "pb":
		s.A, s.B = push(s.A, s.B)
	case "sa":
		swap(s.A)
	case "sb":
		swap(s.B)
	case "ss":
		swap(s.A)
		swap(s.B)
	case "ra":
		rotate(s.A)
	case "rb":
		rotate(s.B)
	case "rr":
		rotate(s.A)
		rotate(s.B)
	case "rra":
		reverseRotate(s.A)
	case "rrb":
		reverseRotate(s.B)
	case "rrr":
		reverseRotate(s.A)
		reverseRotate(s.B)
	default:
		return fmt.Errorf("instruction inconnue : %q", op)
	}
	return nil
}

// IsSorted renvoie vrai si a est triée par ordre croissant et b est vide.
func (s *Stacks) IsSorted() bool {
	return len(s.B) == 0 && IsAscending(s.A)
}

// IsAscending renvoie vrai si les valeurs sont dans l'ordre croissant.
func IsAscending(values []int) bool {
	for i := 1; i < len(values); i++ {
		if values[i-1] > values[i] {
			return false
		}
	}
	return true
}

// push déplace le sommet de from vers le sommet de to.
func push(from, to []int) ([]int, []int) {
	if len(from) == 0 {
		return from, to
	}
	top := from[0]
	from = from[1:]
	to = append([]int{top}, to...)
	return from, to
}

// swap échange les deux premiers éléments.
func swap(s []int) {
	if len(s) < 2 {
		return
	}
	s[0], s[1] = s[1], s[0]
}

// rotate : le premier élément devient le dernier.
func rotate(s []int) {
	if len(s) < 2 {
		return
	}
	first := s[0]
	copy(s, s[1:])
	s[len(s)-1] = first
}

// reverseRotate : le dernier élément devient le premier.
func reverseRotate(s []int) {
	if len(s) < 2 {
		return
	}
	last := s[len(s)-1]
	copy(s[1:], s[:len(s)-1])
	s[0] = last
}
