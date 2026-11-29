// Package solver calcule la liste d'instructions qui trie la pile a.
//
//   - jusqu'à 7 nombres : recherche en largeur (BFS), on obtient le minimum exact ;
//   - au-delà : algorithme glouton "coût minimum" (on déplace à chaque fois
//     l'élément le moins cher à placer), puis on simplifie la liste obtenue.
package solver

import (
	"sort"

	"push-swap/internal/stack"
)

// Seuil en dessous duquel on fait une recherche exhaustive.
const bfsLimit = 7

// Solve renvoie les instructions qui trient values (values[0] = sommet de a).
func Solve(values []int) []string {
	if len(values) < 2 || stack.IsAscending(values) {
		return nil
	}
	ranks := normalize(values)
	if len(ranks) <= bfsLimit {
		return bfs(ranks)
	}

	// On essaie plusieurs variantes et on garde la plus courte.
	var best []string
	for keep := 3; keep <= 5; keep++ {
		for first := 1; first <= 2; first++ {
			ops := optimize(greedy(ranks, keep, first))
			if best == nil || len(ops) < len(best) {
				best = ops
			}
		}
	}
	return best
}

// normalize remplace chaque valeur par son rang (0 = plus petite valeur).
func normalize(values []int) []int {
	sorted := make([]int, len(values))
	copy(sorted, values)
	sort.Ints(sorted)
	rank := make(map[int]int, len(values))
	for i, v := range sorted {
		rank[v] = i
	}
	ranks := make([]int, len(values))
	for i, v := range values {
		ranks[i] = rank[v]
	}
	return ranks
}

// ---------- Petites listes : BFS ----------

var allOps = []string{"sa", "sb", "ss", "pa", "pb", "ra", "rb", "rr", "rra", "rrb", "rrr"}

// inverse de chaque instruction, pour ne pas annuler le coup précédent.
var inverse = map[string]string{
	"sa": "sa", "sb": "sb", "ss": "ss",
	"pa": "pb", "pb": "pa",
	"ra": "rra", "rb": "rrb", "rr": "rrr",
	"rra": "ra", "rrb": "rb", "rrr": "rr",
}

type node struct {
	parent int
	op     string
}

// key encode l'état des deux piles en chaîne (les rangs tiennent sur un octet).
func key(s *stack.Stacks) string {
	b := make([]byte, 0, len(s.A)+len(s.B)+1)
	for _, v := range s.A {
		b = append(b, byte(v))
	}
	b = append(b, '|')
	for _, v := range s.B {
		b = append(b, byte(v))
	}
	return string(b)
}

func bfs(ranks []int) []string {
	start := stack.New(ranks)
	states := []*stack.Stacks{start}
	nodes := []node{{parent: -1}}
	visited := map[string]bool{key(start): true}

	for i := 0; i < len(states); i++ {
		cur := states[i]
		for _, op := range allOps {
			if nodes[i].op != "" && inverse[nodes[i].op] == op {
				continue
			}
			next := &stack.Stacks{
				A: append([]int{}, cur.A...),
				B: append([]int{}, cur.B...),
			}
			_ = next.Exec(op)
			k := key(next)
			if visited[k] {
				continue
			}
			visited[k] = true
			states = append(states, next)
			nodes = append(nodes, node{parent: i, op: op})
			if next.IsSorted() {
				return path(nodes, len(nodes)-1)
			}
		}
	}
	return nil
}

// path remonte les parents pour reconstruire la liste d'instructions.
func path(nodes []node, i int) []string {
	var ops []string
	for ; nodes[i].parent != -1; i = nodes[i].parent {
		ops = append(ops, nodes[i].op)
	}
	for l, r := 0, len(ops)-1; l < r; l, r = l+1, r-1 {
		ops[l], ops[r] = ops[r], ops[l]
	}
	return ops
}

// ---------- Grandes listes : glouton coût minimum ----------

// sorter garde l'état des piles et la liste des instructions jouées.
type sorter struct {
	s   *stack.Stacks
	ops []string
}

func (t *sorter) do(op string, times int) {
	for i := 0; i < times; i++ {
		_ = t.s.Exec(op)
		t.ops = append(t.ops, op)
	}
}

// greedy :
//  1. pousse `first` éléments dans b ;
//  2. tant que a contient plus de `keep` éléments, pousse dans b l'élément
//     le moins cher, b restant triée par ordre décroissant (en rotation) ;
//  3. trie les éléments restants dans a (BFS, au plus 5 éléments) ;
//  4. remet chaque élément de b dans a au bon endroit, toujours le moins cher ;
//  5. fait tourner a pour mettre le minimum au sommet.
func greedy(ranks []int, keep, first int) []string {
	t := &sorter{s: stack.New(ranks)}

	for i := 0; i < first && len(t.s.A) > keep; i++ {
		t.do("pb", 1)
	}
	for len(t.s.A) > keep {
		t.moveCheapest(t.s.A, t.s.B, targetInB, "a")
	}

	t.sortRemainingA()

	for len(t.s.B) > 0 {
		t.moveCheapest(t.s.B, t.s.A, targetInA, "b")
	}

	minIdx := indexOfMin(t.s.A)
	up, down := minIdx, len(t.s.A)-minIdx
	if up <= down {
		t.do("ra", up)
	} else {
		t.do("rra", down)
	}
	return t.ops
}

// sortRemainingA met a dans l'ordre (à une rotation près) en n'utilisant
// que sa, ra et rra, pour ne pas toucher b. Recherche en largeur : a contient
// au plus 5 éléments ici, donc très peu d'états.
func (t *sorter) sortRemainingA() {
	start := normalize(t.s.A) // rangs 0..4 : tiennent sur un octet dans key()
	if isRotatedSorted(start) {
		return
	}
	type state struct {
		a   []int
		ops []string
	}
	queue := []state{{a: start}}
	visited := map[string]bool{key(&stack.Stacks{A: start}): true}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, op := range []string{"sa", "ra", "rra"} {
			s := &stack.Stacks{A: append([]int{}, cur.a...)}
			_ = s.Exec(op)
			k := key(s)
			if visited[k] {
				continue
			}
			visited[k] = true
			ops := append(append([]string{}, cur.ops...), op)
			if isRotatedSorted(s.A) {
				for _, o := range ops {
					t.do(o, 1)
				}
				return
			}
			queue = append(queue, state{a: s.A, ops: ops})
		}
	}
}

// targetInB : index de l'élément de b sous lequel x doit être placé
// (le plus grand élément plus petit que x, sinon le maximum de b).
func targetInB(b []int, x int) int {
	best := -1
	for i, v := range b {
		if v < x && (best == -1 || v > b[best]) {
			best = i
		}
	}
	if best == -1 {
		return indexOfMax(b)
	}
	return best
}

// targetInA : index de l'élément de a au-dessus duquel x doit être placé
// (le plus petit élément plus grand que x, sinon le minimum de a).
func targetInA(a []int, x int) int {
	best := -1
	for i, v := range a {
		if v > x && (best == -1 || v < a[best]) {
			best = i
		}
	}
	if best == -1 {
		return indexOfMin(a)
	}
	return best
}

// move décrit comment amener un élément et sa cible au sommet de leur pile.
type move struct {
	srcUp, srcDown int // rotations de la pile source
	dstUp, dstDown int // rotations de la pile destination
	mode           int // 0: up/up, 1: down/down, 2: up/down, 3: down/up
	cost           int
}

func newMove(i, srcLen, j, dstLen int) move {
	m := move{srcUp: i, srcDown: (srcLen - i) % srcLen, dstUp: j}
	if dstLen > 0 {
		m.dstDown = (dstLen - j) % dstLen
	}
	costs := []int{
		max(m.srcUp, m.dstUp),
		max(m.srcDown, m.dstDown),
		m.srcUp + m.dstDown,
		m.srcDown + m.dstUp,
	}
	m.mode, m.cost = 0, costs[0]
	for k, c := range costs {
		if c < m.cost {
			m.mode, m.cost = k, c
		}
	}
	return m
}

// moveCheapest choisit l'élément de src le moins cher à placer dans dst,
// fait les rotations nécessaires puis le pousse. from vaut "a" ou "b".
func (t *sorter) moveCheapest(src, dst []int, target func([]int, int) int, from string) {
	var best move
	for i, x := range src {
		j := 0
		if len(dst) > 0 {
			j = target(dst, x)
		}
		m := newMove(i, len(src), j, len(dst))
		if i == 0 || m.cost < best.cost {
			best = m
		}
		if best.cost == 0 {
			break
		}
	}

	rs, rd, rrs, rrd, push := "ra", "rb", "rra", "rrb", "pb"
	if from == "b" {
		rs, rd, rrs, rrd, push = "rb", "ra", "rrb", "rra", "pa"
	}

	switch best.mode {
	case 0:
		both := min(best.srcUp, best.dstUp)
		t.do("rr", both)
		t.do(rs, best.srcUp-both)
		t.do(rd, best.dstUp-both)
	case 1:
		both := min(best.srcDown, best.dstDown)
		t.do("rrr", both)
		t.do(rrs, best.srcDown-both)
		t.do(rrd, best.dstDown-both)
	case 2:
		t.do(rs, best.srcUp)
		t.do(rrd, best.dstDown)
	case 3:
		t.do(rrs, best.srcDown)
		t.do(rd, best.dstUp)
	}
	t.do(push, 1)
}

// isRotatedSorted : a est triée à une rotation près.
func isRotatedSorted(a []int) bool {
	breaks := 0
	for i := range a {
		if a[i] > a[(i+1)%len(a)] {
			breaks++
		}
	}
	return breaks <= 1
}

func indexOfMin(s []int) int {
	idx := 0
	for i, v := range s {
		if v < s[idx] {
			idx = i
		}
	}
	return idx
}

func indexOfMax(s []int) int {
	idx := 0
	for i, v := range s {
		if v > s[idx] {
			idx = i
		}
	}
	return idx
}

// ---------- Simplification de la liste ----------

// optimize applique des simplifications jusqu'à ce que plus rien ne change :
// deux instructions qui s'annulent sont supprimées (ra/rra, pa/pb...),
// et ra+rb, rra+rrb, sa+sb sont fusionnés en rr, rrr, ss.
func optimize(ops []string) []string {
	merge := map[[2]string]string{
		{"ra", "rb"}: "rr", {"rb", "ra"}: "rr",
		{"rra", "rrb"}: "rrr", {"rrb", "rra"}: "rrr",
		{"sa", "sb"}: "ss", {"sb", "sa"}: "ss",
	}
	cancel := map[[2]string]bool{
		{"ra", "rra"}: true, {"rra", "ra"}: true,
		{"rb", "rrb"}: true, {"rrb", "rb"}: true,
		{"rr", "rrr"}: true, {"rrr", "rr"}: true,
		{"pa", "pb"}: true, {"pb", "pa"}: true,
		{"sa", "sa"}: true, {"sb", "sb"}: true, {"ss", "ss"}: true,
	}

	changed := true
	for changed {
		changed = false
		var out []string
		for _, op := range ops {
			if n := len(out); n > 0 {
				pair := [2]string{out[n-1], op}
				if cancel[pair] {
					out = out[:n-1]
					changed = true
					continue
				}
				if m, ok := merge[pair]; ok {
					out[n-1] = m
					changed = true
					continue
				}
			}
			out = append(out, op)
		}
		ops = out
	}
	return ops
}
