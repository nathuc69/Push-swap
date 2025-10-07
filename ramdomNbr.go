package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

// CreateRandomFile crée un fichier contenant 'count' nombres entiers distincts aléatoires,
// tous écrits sur une seule ligne, séparés par des espaces.
func CreateRandomFile(filename string, count int, max int) error {
	if count > max {
		return fmt.Errorf("count ne peut pas être supérieur à max")
	}

	rand.Seed(time.Now().UnixNano())

	nums := make(map[int]bool)
	for len(nums) < count {
		n := rand.Intn(max)
		nums[n] = true
	}

	// Convertir la map en slice
	result := make([]string, 0, count)
	for n := range nums {
		result = append(result, fmt.Sprintf("%d", n))
	}

	// Joindre les nombres avec un espace
	content := strings.Join(result, " ")

	// Écrire dans le fichier
	return os.WriteFile(filename, []byte(content), 0644)
}

func main() {
	// Exemple : crée un fichier "numbers.txt" avec 100 nombres distincts de 0 à 999
	if err := CreateRandomFile("numbers.txt", 100, 1000); err != nil {
		fmt.Println("Erreur :", err)
	} else {
		fmt.Println("✅ Fichier numbers.txt généré avec 100 nombres aléatoires sur une ligne.")
	}
}
