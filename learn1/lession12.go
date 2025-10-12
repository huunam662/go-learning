// Nil slices
// The zero value of a slice is nil.

// A nil slice has a length and capacity of 0 and has no underlying array.

package main

func main() {

	var numbers = []int{}

	if numbers == nil || len(numbers) == 0 {
		println("numbers is empty")
	}
}
