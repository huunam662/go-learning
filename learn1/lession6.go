// Arrays
// The type [n]T is an array of n values of type T.

// The expression

// var a [10]int
// declares a variable a as an array of ten integers.

// An array's length is part of its type, so arrays cannot be resized. This seems limiting, but don't worry; Go provides a convenient way of working with arrays.

package main

import "fmt"

func main() {

	nums := [5]int{}

	var numbers = [5]int{}

	for i := 0; i < 5; i++ {
		numbers[i] = i
		nums[i] = i
	}

	fmt.Println(nums)
	fmt.Println(numbers)

}
