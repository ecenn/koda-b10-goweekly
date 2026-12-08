package main

import "github.com/ecenn/koda-b10-goweekly/internal/processnum"

func main() {
	// CASE 1
	// var numbers []int            // input nil
	// var numbers = []int{}        // input kosong
	var numbers = []int{1, 2, 3} // input valid
	processnum.ProcessNum(numbers, processnum.CBPlusTwo)
}
