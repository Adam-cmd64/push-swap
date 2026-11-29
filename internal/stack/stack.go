package stack

import "fmt"

type Stacks struct {
	A []int
	B []int
}

func New(values []int) *Stacks {
	a := make([]int, len(values))
	copy(a, values)
	return &Stacks{A: a, B: []int{}}
}

var validOps = map[string]bool{
	"pa": true, "pb": true,
	"sa": true, "sb": true, "ss": true,
	"ra": true, "rb": true, "rr": true,
	"rra": true, "rrb": true, "rrr": true,
}

func IsValidOp(op string) bool {
	return validOps[op]
}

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

func (s *Stacks) IsSorted() bool {
	return len(s.B) == 0 && IsAscending(s.A)
}

func IsAscending(values []int) bool {
	for i := 1; i < len(values); i++ {
		if values[i-1] > values[i] {
			return false
		}
	}
	return true
}

func push(from, to []int) ([]int, []int) {
	if len(from) == 0 {
		return from, to
	}
	top := from[0]
	from = from[1:]
	to = append([]int{top}, to...)
	return from, to
}

func swap(s []int) {
	if len(s) < 2 {
		return
	}
	s[0], s[1] = s[1], s[0]
}

func rotate(s []int) {
	if len(s) < 2 {
		return
	}
	first := s[0]
	copy(s, s[1:])
	s[len(s)-1] = first
}

func reverseRotate(s []int) {
	if len(s) < 2 {
		return
	}
	last := s[len(s)-1]
	copy(s[1:], s[:len(s)-1])
	s[0] = last
}
