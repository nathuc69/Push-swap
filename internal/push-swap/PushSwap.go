package pushswap

import (
	instructions "Pushswap/utils"
	utils "Pushswap/utils"

	"fmt"
)

func Pushswap() {
	dataA, err := instructions.ParseData()
	if err != nil {
		fmt.Println("Error")
		return
	}
	seen := make(map[int]bool)
	for _, n := range dataA {
		if seen[n] {
			fmt.Println("Error")
			return
		}
		seen[n] = true
	}
	if dataA == nil || len(dataA) == 0 {
		return
	}
	if utils.IsSorted(dataA) {
		return
	}
	for i := 0; i < len(dataA)-1; i++ {
		val := dataA[i]
		for j := i + 1; j < len(dataA); j++ {
			if dataA[j] == val {
				fmt.Println("Error")
				return
			}
		}
	}
	Result := []string{}
	count := 0
	dataA, Result, count = SortStack(dataA)
	for i := 0; i < len(Result); i++ {
		fmt.Println(Result[i])
	}
	fmt.Println("résultat trouvé en", count, "étapes")

}
func SortStack(dataA []int) ([]int, []string, int) {
	dataB := []int{}
	Result := []string{}
	count := 0

	// Utilise le préfixe Pushswap. pour chaque fonction
	for len(dataA) > 3 {
		minIdx := 0
		for i := 1; i < len(dataA); i++ {
			if dataA[i] < dataA[minIdx] {
				minIdx = i
			}
		}
		if minIdx <= len(dataA)/2 {
			for i := 0; i < minIdx; i++ {
				dataA, dataB = instructions.Ra(dataA, dataB)
				Result = append(Result, "ra")
				count++
			}
		} else {
			for i := 0; i < len(dataA)-minIdx; i++ {
				dataA, dataB = instructions.Rra(dataA, dataB)
				Result = append(Result, "rra")
				count++
			}
		}
		dataA, dataB = instructions.Pb(dataA, dataB)
		Result = append(Result, "pb")
		count++
	}

	if len(dataA) == 3 {
		if dataA[0] > dataA[1] && dataA[1] < dataA[2] && dataA[0] < dataA[2] {
			dataA, dataB = instructions.Sa(dataA, dataB)
			Result = append(Result, "sa")
			count++
		} else if dataA[0] > dataA[1] && dataA[1] > dataA[2] {
			dataA, dataB = instructions.Sa(dataA, dataB)
			Result = append(Result, "sa")
			count++
			dataA, dataB = instructions.Rra(dataA, dataB)
			Result = append(Result, "rra")
			count++
		} else if dataA[0] > dataA[1] && dataA[1] < dataA[2] && dataA[0] > dataA[2] {
			dataA, dataB = instructions.Ra(dataA, dataB)
			Result = append(Result, "ra")
			count++
		} else if dataA[0] < dataA[1] && dataA[1] > dataA[2] && dataA[0] < dataA[2] {
			dataA, dataB = instructions.Sa(dataA, dataB)
			Result = append(Result, "sa")
			count++
			dataA, dataB = instructions.Ra(dataA, dataB)
			Result = append(Result, "ra")
			count++
		} else if dataA[0] < dataA[1] && dataA[1] > dataA[2] && dataA[0] > dataA[2] {
			dataA, dataB = instructions.Rra(dataA, dataB)
			Result = append(Result, "rra")
			count++
		}
	}

	for len(dataB) > 0 {
		if dataB[0] < dataA[0] {
			dataA, dataB = instructions.Pa(dataA, dataB)
			Result = append(Result, "pa")
			count++
		} else if dataB[0] > dataA[len(dataA)-1] {
			dataA, dataB = instructions.Pa(dataA, dataB)
			Result = append(Result, "pa")
			count++
			dataA, dataB = instructions.Ra(dataA, dataB)
			Result = append(Result, "ra")
			count++
		} else {
			rot := 0
			for rot < len(dataA) && dataB[0] > dataA[rot] {
				rot++
			}
			for i := 0; i < rot; i++ {
				dataA, dataB = instructions.Ra(dataA, dataB)
				Result = append(Result, "ra")
				count++
			}
			dataA, dataB = instructions.Pa(dataA, dataB)
			Result = append(Result, "pa")
			count++
			for i := 0; i < rot; i++ {
				dataA, dataB = instructions.Rra(dataA, dataB)
				Result = append(Result, "rra")
				count++
			}
		}
	}
	return dataA, Result, count
}
