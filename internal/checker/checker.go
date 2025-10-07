package checker

import (
	"Pushswap/utils"
	instructions "Pushswap/utils"
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

func Checker() error {
	if len(os.Args) < 2 {
		return errors.New("pas assez d'arguments")
	}
	a, err := instructions.ParseData()
	if err != nil {
		return err
	}
	b := []int{}
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		// Exécute l’instruction sur les piles
		if a, b, err = utils.ApplyInstructions(line, a, b); err != nil {
			return err
		}
	}

	seen := make(map[int]bool)
	for _, n := range a {
		if seen[n] {
			return errors.New("Error") // doublon trouvé
		}
		seen[n] = true
	}
	// aucun doublon

	// Vérifie si trié
	if utils.IsSorted(a) && len(b) == 0 {
		fmt.Println("OK")
	} else {
		fmt.Println("KO")
	}

	return nil

}
