// Creating a slice with make
// Slices can be created with the built-in make function; this is how you create dynamically-sized arrays.

// The make function allocates a zeroed array and returns a slice that refers to that array:

package main

import "fmt"

func main() {

	var numbers = make([]int, 6, 9)

	fmt.Println("Len numbers: ", len(numbers))
	fmt.Println("Cap numbers: ", cap(numbers))

	for i := 0; i < len(numbers); i++ {

		numbers[i] = i * 2

	}

	fmt.Println("numbers: ", numbers) // 2 4 6 8 10 12
	fmt.Println()

}
