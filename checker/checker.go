package checker

import (
	pushswap "Pushswap/push-swap"
	"bufio"
	"fmt"
	"os"
)

func Checker() {
	var instr []string
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		instr = append(instr, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error")
		return

	}
	fmt.Println(instr)
	dataA, err := pushswap.ParseData()
	if err != nil {
		fmt.Println("Error")
		return
	}
	fmt.Println(dataA)

}
