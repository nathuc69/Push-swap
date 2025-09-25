package pushswap

import (
	instructions "Pushswap/utils"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Pushswap() {
	dataA, err := ParseData()
	if err != nil {
		fmt.Println("Error")
		return
	}
	if dataA == nil || len(dataA) == 0 {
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
	dataA, Result = SortStack(dataA)
	for i := 0; i < len(dataA)-1; i++ {
		fmt.Println(Result[i])
	}

}
func SortStack(dataA []int) ([]int, []string) {
	dataB := []int{}
	Result := []string{}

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
			}
		} else {
			for i := 0; i < len(dataA)-minIdx; i++ {
				dataA, dataB = instructions.Rra(dataA, dataB)
				Result = append(Result, "rra")
			}
		}
		dataA, dataB = instructions.Pb(dataA, dataB)
		Result = append(Result, "pb")
	}

	if len(dataA) == 3 {
		if dataA[0] > dataA[1] && dataA[1] < dataA[2] && dataA[0] < dataA[2] {
			dataA, dataB = instructions.Sa(dataA, dataB)
			Result = append(Result, "sa")
		} else if dataA[0] > dataA[1] && dataA[1] > dataA[2] {
			dataA, dataB = instructions.Sa(dataA, dataB)
			Result = append(Result, "sa")
			dataA, dataB = instructions.Rra(dataA, dataB)
			Result = append(Result, "rra")
		} else if dataA[0] > dataA[1] && dataA[1] < dataA[2] && dataA[0] > dataA[2] {
			dataA, dataB = instructions.Ra(dataA, dataB)
			Result = append(Result, "ra")
		} else if dataA[0] < dataA[1] && dataA[1] > dataA[2] && dataA[0] < dataA[2] {
			dataA, dataB = instructions.Sa(dataA, dataB)
			Result = append(Result, "sa")
			dataA, dataB = instructions.Ra(dataA, dataB)
			Result = append(Result, "ra")
		} else if dataA[0] < dataA[1] && dataA[1] > dataA[2] && dataA[0] > dataA[2] {
			dataA, dataB = instructions.Rra(dataA, dataB)
			Result = append(Result, "rra")
		}
	}

	for len(dataB) > 0 {
		if dataB[0] < dataA[0] {
			dataA, dataB = instructions.Pa(dataA, dataB)
			Result = append(Result, "pa")
		} else if dataB[0] > dataA[len(dataA)-1] {
			dataA, dataB = instructions.Pa(dataA, dataB)
			Result = append(Result, "pa")
			dataA, dataB = instructions.Ra(dataA, dataB)
			Result = append(Result, "ra")
		} else {
			rot := 0
			for rot < len(dataA) && dataB[0] > dataA[rot] {
				rot++
			}
			for i := 0; i < rot; i++ {
				dataA, dataB = instructions.Ra(dataA, dataB)
				Result = append(Result, "ra")
			}
			dataA, dataB = instructions.Pa(dataA, dataB)
			Result = append(Result, "pa")
			for i := 0; i < rot; i++ {
				dataA, dataB = instructions.Rra(dataA, dataB)
				Result = append(Result, "rra")
			}
		}
	}

	return dataA, Result
}

func ParseData() ([]int, error) {
	if len(os.Args) != 2 {
		return nil, nil
	}
	Args := os.Args[1]
	Arguments := strings.Fields(Args)

	integers, err := stringsToIntegers(Arguments)
	if err != nil {
		return nil, err
	}
	return integers, nil

}

func stringsToIntegers(lines []string) ([]int, error) {
	integers := make([]int, 0, len(lines))
	for _, line := range lines {
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		integers = append(integers, n)
	}
	return integers, nil
}
