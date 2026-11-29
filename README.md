# push-swap

Projet Go, Ynov B1 Cybersécurité.

- `push-swap` : affiche la liste d'instructions qui trie la pile `a`
- `checker` : lit des instructions sur l'entrée standard, les exécute et affiche `OK` ou `KO`

## Compilation

```bash
go build -o push-swap ./cmd/push-swap
go build -o checker ./cmd/checker
```

## Utilisation

```bash
$ ./push-swap "2 1 3 6 5 8"
pb
pb
ra
sa
rrr
pa
pa

$ ARG="4 67 3 87 23"; ./push-swap "$ARG" | ./checker "$ARG"
OK

$ ./push-swap "0 one 2 3"
Error
```

## Instructions

- `pa` / `pb` : push vers `a` / vers `b`
- `sa` / `sb` / `ss` : swap des 2 premiers éléments
- `ra` / `rb` / `rr` : rotation (le premier devient le dernier)
- `rra` / `rrb` / `rrr` : rotation inverse (le dernier devient le premier)

## Erreurs

`Error` sur la sortie d'erreur si :

- un argument n'est pas un entier
- il y a un doublon
- (checker) une instruction est inconnue ou mal écrite

## Algorithme

- 7 nombres ou moins : BFS, donc solution la plus courte
- plus de 7 : algorithme glouton, on déplace à chaque fois l'élément qui coûte le moins de rotations, puis on simplifie la liste (`ra` + `rb` = `rr`, etc.)
- environ 540 instructions pour 100 nombres, 5 100 pour 500

## Tests

```bash
go test ./...
```

## Structure

```
cmd/checker/       programme checker
cmd/push-swap/     programme push-swap
internal/parser/   lecture et validation des arguments
internal/stack/    piles et instructions
internal/solver/   algorithme de tri
```
