package utils

import "errors"

func ApplyInstructions(instr string, a, b []int) ([]int, []int, error) {
	switch instr {
	case "sa":
		a, b = Sa(a, b)
		return a, b, nil
	case "sb":
		a, b = Sb(a, b)
		return a, b, nil
	case "ss":
		a, b = Ss(a, b)
		return a, b, nil
	case "pa":
		a, b = Pa(a, b)
		return a, b, nil
	case "pb":
		a, b = Pb(a, b)
		return a, b, nil
	case "ra":
		a, b = Ra(a, b)
		return a, b, nil
	case "rb":
		a, b = Rb(a, b)
		return a, b, nil
	case "rr":
		a, b = Rr(a, b)
		return a, b, nil
	case "rra":
		a, b = Rra(a, b)
		return a, b, nil
	case "rrb":
		a, b = Rrb(a, b)
		return a, b, nil
	case "rrr":
		a, b = Rrr(a, b)
		return a, b, nil
	default:
		return a, b, errors.New("invalid instruction")
	}
}
