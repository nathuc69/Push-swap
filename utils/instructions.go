package utils

func Pa(dataA, dataB []int) ([]int, []int) {
	if len(dataB) == 0 {
		return dataA, dataB
	}
	dataA = append([]int{dataB[0]}, dataA...)
	dataB = dataB[1:]
	return dataA, dataB
}

func Pb(dataA, dataB []int) ([]int, []int) {
	if len(dataA) == 0 {
		return dataA, dataB
	}
	dataB = append([]int{dataA[0]}, dataB...)
	dataA = dataA[1:]
	return dataA, dataB
}

func Sa(dataA, dataB []int) ([]int, []int) {
	if len(dataA) == 0 {
		return dataA, dataB
	}
	if len(dataA) == 1 {
		return dataA, dataB
	}
	dataA[0], dataA[1] = dataA[1], dataA[0]
	return dataA, dataB
}

func Sb(dataA, dataB []int) ([]int, []int) {
	if len(dataB) == 0 {
		return dataA, dataB
	}
	if len(dataB) == 1 {
		return dataA, dataB
	}
	dataB[0], dataB[1] = dataB[1], dataB[0]
	return dataA, dataB
}

func Ss(dataA, dataB []int) ([]int, []int) {
	dataA, dataB = Sa(dataA, dataB)
	dataA, dataB = Sb(dataA, dataB)
	return dataA, dataB
}

func Ra(dataA, dataB []int) ([]int, []int) {
	if len(dataA) == 0 {
		return dataA, dataB
	}
	first := dataA[0]
	dataA = dataA[1:]
	dataA = append(dataA, first)
	return dataA, dataB
}
func Rb(dataA, dataB []int) ([]int, []int) {
	if len(dataB) == 0 {
		return dataA, dataB
	}
	first := dataB[0]
	dataB = dataB[1:]
	dataB = append(dataB, first)
	return dataA, dataB
}
func Rr(dataA, dataB []int) ([]int, []int) {
	dataA, dataB = Ra(dataA, dataB)
	dataA, dataB = Rb(dataA, dataB)
	return dataA, dataB
}
func Rra(dataA, dataB []int) ([]int, []int) {
	if len(dataA) == 0 {
		return dataA, dataB
	}
	last := dataA[len(dataA)-1]
	dataA = dataA[:len(dataA)-1]
	dataA = append([]int{last}, dataA...)
	return dataA, dataB
}
func Rrb(dataA, dataB []int) ([]int, []int) {
	if len(dataB) == 0 {
		return dataA, dataB
	}
	last := dataB[len(dataB)-1]
	dataB = dataB[:len(dataB)-1]
	dataB = append([]int{last}, dataB...)
	return dataA, dataB
}
func Rrr(dataA, dataB []int) ([]int, []int) {
	dataA, dataB = Rra(dataA, dataB)
	dataA, dataB = Rrb(dataA, dataB)
	return dataA, dataB
}
