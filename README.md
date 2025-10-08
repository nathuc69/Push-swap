# Push-Swap (Go)

# Description

Push-Swap est un projet d’algorithmie en Go (Golang) visant à trier une pile d’entiers à l’aide d’un ensemble limité d’instructions et de deux piles (a et b).
Le but est de générer la plus courte séquence d’opérations possible pour effectuer le tri.

Deux exécutables sont fournis :

push-swap → calcule la séquence d’instructions minimale pour trier la pile.

checker → vérifie qu’une séquence donnée trie effectivement la pile.

# Objectifs du projet

Comprendre et manipuler les piles (stack a et stack b)

Implémenter un algorithme de tri efficace

Gérer les erreurs d’entrée et d’exécution

Organiser un projet Go avec cmd/, internal/, utils/

Respecter les bonnes pratiques de Go

# Instructions autorisées

Commande	Action
pa	Push le premier élément de b vers a
pb	Push le premier élément de a vers b
sa	Swap les deux premiers éléments de a
sb	Swap les deux premiers éléments de b
ss	Exécute sa et sb
ra	Fait tourner a vers le haut
rb	Fait tourner b vers le haut
rr	Exécute ra et rb
rra	Fait tourner a vers le bas
rrb	Fait tourner b vers le bas
rrr	Exécute rra et rrb

# Structure du projet
.
├── cmd/
│   ├── checker/
│   │   └── main.go          # Entrée du programme checker
│   └── push-swap/
│       └── main.go          # Entrée du programme push-swap
│
├── internal/
│   ├── checker/
│   │   └── checker.go       # Logique principale du checker
│   └── push-swap/
│       └── PushSwap.go      # Logique principale du tri
│
├── utils/
│   ├── ApplyInstruc.go      # Application des instructions
│   ├── IsSorted.go          # Vérification du tri
│   ├── instructions.go      # Liste et gestion des instructions
│   ├── parsedata.go         # Parsing et validation des entrées
│
├── randomNbr.go             # Génération de nombres aléatoires (outil de test)
├── numbers.txt              # Fichier d’exemples
├── checker                  # Binaire compilé (checker)
├── push-swap                # Binaire compilé (push-swap)
└── go.mod

# Utilisation

1. Générer la séquence de tri
$ ./push-swap "2 1 3 6 5 8"
pb
pb
ra
sa
rrr
pa
pa

2. Vérifier avec le checker
$ ARG="2 1 3 6 5 8"
$ ./push-swap "$ARG" | ./checker "$ARG"
OK

3. Gérer les erreurs
$ ./push-swap "0 one 2 3"
Error

$ ./checker "3 2 one 0"
Error

4. Tester le nombre d’instructions
$ ARG="4 67 3 87 23"
$ ./push-swap "$ARG" | wc -l
6
$ ./push-swap "$ARG" | ./checker "$ARG"
OK

Exemples d’exécution
Exemple de tri
Init:
a: 2 1 3 6 8 5
b:

sa
pb
pb
ra
rrr
pa
pa

Résultat:
a: 1 2 3 5 6 8
b:

# Gestion des erreurs

Le programme affiche Error\n si :

Un argument n’est pas un entier

Il y a des doublons

Une instruction est invalide

Mauvais format d’entrée

Si aucun argument n’est donné, aucune sortie n’est produite.

# Tests unitaires

Des tests peuvent être ajoutés dans un dossier tests/ :

$ go test ./...


Tests recommandés :

Vérification du tri (IsSorted)

Application correcte des instructions (ApplyInstruc)

Parsing et détection d’erreurs (parsedata)

Comportement de checker sur des séquences valides/invalides

# Concepts clés appris

Manipulation de stacks en Go

Implémentation d’un algorithme de tri non comparatif

Optimisation du nombre d’opérations

Architecture Go modulaire (cmd, internal, utils)

Gestion rigoureuse des erreurs et entrées utilisateur

# Auteurs

Projet réalisé par nallain et tdumouli en Go (Golang)
Dans le cadre de la formation Zone01– Projet Push-Swap