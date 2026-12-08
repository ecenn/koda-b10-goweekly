package main

import (
	"github.com/ecenn/koda-b10-goweekly/internal/geometry"
	"github.com/ecenn/koda-b10-goweekly/internal/processnum"
)

func main() {
	// CASE 1 - package processnum
	// var numbers []int            // input nil
	// var numbers = []int{}        // input kosong
	var numbers = []int{1, 2, 3} // input valid
	processnum.ProcessNum(numbers, processnum.CBPlusTwo)

	// CASE 2 -

	// CASE 3 -

	// CASE 4 - package geometry
	d := geometry.Data{
		Cube: geometry.Cube{Side: 4.0},
		Tube: geometry.Tube{Radius: 10.0, Height: 5.0},
	}
	geometry.Calculate(d)
}
