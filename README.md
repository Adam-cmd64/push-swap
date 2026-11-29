# push-swap

Projet Go, Ynov Campus, Bachelor 1 Cybersécurité.

Deux programmes qui trient une liste d'entiers à l'aide de deux piles (`a` et `b`) et d'un jeu de 11 instructions :

- **push-swap** calcule et affiche une liste d'instructions, la plus courte possible, qui trie la pile `a` ;
- **checker** lit une liste d'instructions sur l'entrée standard, l'exécute et affiche `OK` si `a` est triée et `b` vide, `KO` sinon.

Dans le contexte du sujet, les entiers sont des *EventRecordID* de journaux Windows récupérés dans le désordre lors d'une investigation. Un ID qui n'est pas un nombre ou qui apparaît deux fois signale un export corrompu : le programme le refuse avec `Error`.

## Compilation

```bash
go build -o push-swap ./cmd/push-swap
go build -o checker ./cmd/checker
```

Seuls les packages standard de Go sont utilisés (Go 1.22 ou plus récent).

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

$ ARG="4 67 3 87 23"; ./push-swap "$ARG" | wc -l
6
$ ARG="4 67 3 87 23"; ./push-swap "$ARG" | ./checker "$ARG"
OK

$ echo -e "rra\npb\nsa\nrra\npa" | ./checker "3 2 1 0"
OK

$ ./push-swap "48213 48209 48215 48209 48212"
Error
```

Les nombres peuvent être donnés en une seule chaîne (`"3 2 1"`) ou en plusieurs arguments (`3 2 1`). Le premier nombre est le sommet de la pile.

### Instructions

| Instruction | Effet |
|---|---|
| `pa` / `pb` | déplace le sommet de `b` vers `a` / de `a` vers `b` |
| `sa` / `sb` / `ss` | échange les 2 premiers éléments de `a` / `b` / des deux |
| `ra` / `rb` / `rr` | rotation : le premier élément devient le dernier |
| `rra` / `rrb` / `rrr` | rotation inverse : le dernier élément devient le premier |

### Erreurs

`Error` est affiché sur la sortie d'erreur (code de retour 1) quand :

- un argument n'est pas un entier (`one`, `2.5`, nombre trop grand...) ;
- un nombre apparaît deux fois ;
- *(checker)* une instruction n'existe pas ou est mal écrite (`SA`, ` sa`, `rrrr`...).

Sans argument, les deux programmes n'affichent rien.

## Algorithme

Les valeurs sont d'abord remplacées par leur rang (0 pour la plus petite), ce qui simplifie les comparaisons.

**Jusqu'à 7 nombres :** recherche en largeur (BFS) sur tous les états possibles des deux piles. Le premier état trié trouvé donne la solution la plus courte possible. Avec 7 nombres il y a au plus 7! × 8 = 40 320 états, donc c'est instantané.

**Au-delà :** algorithme glouton par coût minimum :

1. on pousse un ou deux éléments dans `b` ;
2. tant que `a` contient plus de 3 à 5 éléments, on calcule pour chaque élément de `a` le nombre de rotations nécessaires pour l'amener au sommet **et** placer `b` au bon endroit (`b` reste triée en ordre décroissant). Les rotations des deux piles dans le même sens sont combinées (`rr`, `rrr`). On pousse l'élément le moins cher ;
3. on trie les quelques éléments restants dans `a` (petit BFS avec `sa`, `ra`, `rra`) ;
4. on remet les éléments de `b` dans `a` de la même façon, toujours le moins cher en premier ;
5. on fait tourner `a` pour amener le minimum au sommet.

Plusieurs variantes (nombre d'éléments poussés au début, nombre d'éléments gardés dans `a`) sont testées et on garde la plus courte. Enfin la liste est simplifiée : `ra` suivi de `rra` s'annulent, `ra` + `rb` deviennent `rr`, etc.

### Résultats (30 listes aléatoires par taille)

| Taille | Moyenne | Maximum |
|---|---|---|
| 3 | 1 | 2 |
| 5 | 4 | 7 |
| 100 | ~540 | ~585 |
| 500 | ~5 070 | ~5 320 |

## Tests

```bash
go test ./...
```

- `parser` : entiers valides, négatifs, espaces, mots, décimaux, doublons, dépassement ;
- `stack` : chacune des 11 instructions, cas des piles vides, exemple complet du sujet ;
- `solver` : exemples du sujet, les 120 permutations de 5 nombres, listes aléatoires jusqu'à 500 éléments, simplification.

## Structure

```
push-swap/
├── cmd/
│   ├── checker/main.go       # programme checker
│   └── push-swap/main.go     # programme push-swap
├── internal/
│   ├── parser/               # lecture et validation des arguments
│   ├── stack/                # piles a et b, les 11 instructions
│   └── solver/               # algorithme de tri
├── go.mod
└── README.md
```
