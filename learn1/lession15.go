// Appending to a slice
// It is common to append new elements to a slice, and so Go provides a built-in append function. The documentation of the built-in package describes append.

// func append(s []T, vs ...T) []T
// The first parameter s of append is a slice of type T, and the rest are T values to append to the slice.

// The resulting value of append is a slice containing all the elements of the original slice plus the provided values.

// If the backing array of s is too small to fit all the given values a bigger array will be allocated. The returned slice will point to the newly allocated array.

// (To learn more about slices, read the Slices: usage and internals article.)

package main

import "fmt"

var (
	a = []int{}
)

func printlnAppend(a []int) {
	fmt.Println("a: ", a, " len ", len(a), " cap ", cap(a))
}

func main() {

	a = append(a, 1)
	printlnAppend(a) // [1] len 1 cap 1

	a = append(a, 2, 3, 4, 5)
	printlnAppend(a) // [1, 2, 3, 4, 5] len 5 cap 5

	a = append(a, a...)
	printlnAppend(a) // [1, 2, 3, 4, 5, 1, 2, 3, 4, 5] len 10 cap 10

	b := a
	printlnAppend(b) // [1, 2, 3, 4, 5, 1, 2, 3, 4, 5] len 10 cap 10

}
