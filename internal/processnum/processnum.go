package processnum

import (
	"errors"
	"fmt"
)

func ProcessNum(nums []int, callback func(int) int) {
	// recover
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Recover: %s\n", r)
		}
	}()

	// error handling
	if nums == nil {
		err := errors.New("No data provided")
		fmt.Println("Error:", err)
		return
	}

	// panic
	if len(nums) == 0 {
		panic("Panic: Empty list provided")
	}

	// valid
	for _, num := range nums {
		ans := callback(num)
		fmt.Println(ans)
	}
}

// callback
func CBPlusTwo(num int) int {
	return num + 2
}
