// Slice defaults
// When slicing, you may omit the high or low bounds to use their defaults instead.

// The default is zero for the low bound and the length of the slice for the high bound.

// For the array

// var a [10]int

package main

import "fmt"

var (
	a = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	s = a[:2]
	b = a[4:]
	c = b[1:]
	d = c[1:4]
)

func main() {
	fmt.Println(a) // [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]
	fmt.Println(s) // [1, 2]
	fmt.Println(b) // [5, 6, 7, 8, 9, 10]
	fmt.Println(c) // [6, 7, 8, 9, 10]
	fmt.Println(d) // [7, 8, 9]
}
