package solver

import (
	"math/rand"
	"testing"

	"push-swap/internal/stack"
)

// run applique ops sur values et indique si le résultat est trié.
func run(values []int, ops []string) bool {
	s := stack.New(values)
	for _, op := range ops {
		if err := s.Exec(op); err != nil {
			return false
		}
	}
	return s.IsSorted()
}

func randomList(r *rand.Rand, n int) []int {
	values := r.Perm(n * 10)[:n]
	for i := range values {
		values[i] -= n * 5 // quelques négatifs
	}
	return values
}

func TestAlreadySorted(t *testing.T) {
	for _, values := range [][]int{{}, {42}, {1, 2, 3, 4, 5}} {
		if ops := Solve(values); len(ops) != 0 {
			t.Errorf("%v est déjà triée, obtenu %v", values, ops)
		}
	}
}

func TestSubjectExamples(t *testing.T) {
	tests := []struct {
		values []int
		max    int
	}{
		{[]int{2, 1, 3, 6, 5, 8}, 7},
		{[]int{4, 67, 3, 87, 23}, 6},
		{[]int{48213, 48209, 48215, 48210, 48212, 48211}, 12},
	}
	for _, tt := range tests {
		ops := Solve(tt.values)
		if !run(tt.values, ops) {
			t.Errorf("%v n'est pas triée par %v", tt.values, ops)
		}
		if len(ops) > tt.max {
			t.Errorf("%v : %d instructions, maximum attendu %d", tt.values, len(ops), tt.max)
		}
	}
}

func TestAllPermutationsOfFive(t *testing.T) {
	values := []int{1, 2, 3, 4, 5}
	var permute func(k int)
	permute = func(k int) {
		if k == len(values) {
			cp := append([]int{}, values...)
			ops := Solve(cp)
			if !run(cp, ops) {
				t.Fatalf("%v n'est pas triée", cp)
			}
			if len(ops) > 12 {
				t.Errorf("%v : %d instructions", cp, len(ops))
			}
			return
		}
		for i := k; i < len(values); i++ {
			values[k], values[i] = values[i], values[k]
			permute(k + 1)
			values[k], values[i] = values[i], values[k]
		}
	}
	permute(0)
}

func TestRandomLists(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for _, n := range []int{2, 3, 6, 7, 8, 10, 20, 50, 100, 500} {
		for i := 0; i < 5; i++ {
			values := randomList(r, n)
			if ops := Solve(values); !run(values, ops) {
				t.Fatalf("liste de %d éléments non triée : %v", n, values)
			}
		}
	}
}

func TestOptimize(t *testing.T) {
	in := []string{"ra", "rb", "pb", "pa", "rra", "ra", "sa", "sb", "rrb", "rra"}
	want := []string{"rr", "ss", "rrr"}
	got := optimize(in)
	if len(got) != len(want) {
		t.Fatalf("obtenu %v, attendu %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("obtenu %v, attendu %v", got, want)
		}
	}
}
