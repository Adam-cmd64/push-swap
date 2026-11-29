package stack

import (
	"reflect"
	"testing"
)

// Reprend l'exemple du sujet, étape par étape.
func TestExampleFromSubject(t *testing.T) {
	s := New([]int{2, 1, 3, 6, 8, 5})

	steps := []struct {
		ops  []string
		a, b []int
	}{
		{[]string{"sa"}, []int{1, 2, 3, 6, 8, 5}, []int{}},
		{[]string{"pb", "pb", "pb"}, []int{6, 8, 5}, []int{3, 2, 1}},
		{[]string{"rb"}, []int{6, 8, 5}, []int{2, 1, 3}},
		{[]string{"rrr"}, []int{5, 6, 8}, []int{3, 2, 1}},
		{[]string{"pa", "pa", "pa"}, []int{1, 2, 3, 5, 6, 8}, []int{}},
	}

	for _, step := range steps {
		for _, op := range step.ops {
			if err := s.Exec(op); err != nil {
				t.Fatal(err)
			}
		}
		if !reflect.DeepEqual(s.A, step.a) || !reflect.DeepEqual(s.B, step.b) {
			t.Fatalf("après %v : a=%v b=%v, attendu a=%v b=%v", step.ops, s.A, s.B, step.a, step.b)
		}
	}
	if !s.IsSorted() {
		t.Error("la pile devrait être triée")
	}
}

func TestOperations(t *testing.T) {
	tests := []struct {
		op         string
		a, b       []int
		wantA, wtB []int
	}{
		{"sa", []int{1, 2, 3}, []int{}, []int{2, 1, 3}, []int{}},
		{"sb", []int{}, []int{4, 5}, []int{}, []int{5, 4}},
		{"ss", []int{1, 2}, []int{3, 4}, []int{2, 1}, []int{4, 3}},
		{"pa", []int{1}, []int{2, 3}, []int{2, 1}, []int{3}},
		{"pb", []int{1, 2}, []int{}, []int{2}, []int{1}},
		{"ra", []int{1, 2, 3}, []int{}, []int{2, 3, 1}, []int{}},
		{"rb", []int{}, []int{1, 2, 3}, []int{}, []int{2, 3, 1}},
		{"rr", []int{1, 2}, []int{3, 4}, []int{2, 1}, []int{4, 3}},
		{"rra", []int{1, 2, 3}, []int{}, []int{3, 1, 2}, []int{}},
		{"rrb", []int{}, []int{1, 2, 3}, []int{}, []int{3, 1, 2}},
		{"rrr", []int{1, 2, 3}, []int{4, 5, 6}, []int{3, 1, 2}, []int{6, 4, 5}},
		// Instructions sans effet sur des piles trop petites
		{"pa", []int{1}, []int{}, []int{1}, []int{}},
		{"sa", []int{1}, []int{}, []int{1}, []int{}},
		{"ra", []int{}, []int{}, []int{}, []int{}},
	}

	for _, tt := range tests {
		s := &Stacks{A: tt.a, B: tt.b}
		if err := s.Exec(tt.op); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(s.A, tt.wantA) || !reflect.DeepEqual(s.B, tt.wtB) {
			t.Errorf("%s : a=%v b=%v, attendu a=%v b=%v", tt.op, s.A, s.B, tt.wantA, tt.wtB)
		}
	}
}

func TestUnknownOp(t *testing.T) {
	s := New([]int{1, 2})
	for _, op := range []string{"", "sa ", "SA", "rrrr", "p"} {
		if err := s.Exec(op); err == nil {
			t.Errorf("%q aurait dû être refusée", op)
		}
		if IsValidOp(op) {
			t.Errorf("IsValidOp(%q) devrait être faux", op)
		}
	}
}

func TestIsSorted(t *testing.T) {
	if !(&Stacks{A: []int{1, 2, 3}, B: []int{}}).IsSorted() {
		t.Error("1 2 3 avec b vide est triée")
	}
	if (&Stacks{A: []int{1, 3, 2}, B: []int{}}).IsSorted() {
		t.Error("1 3 2 n'est pas triée")
	}
	if (&Stacks{A: []int{1, 2}, B: []int{3}}).IsSorted() {
		t.Error("b n'est pas vide")
	}
}
