// Slice length and capacity
// A slice has both a length and a capacity.

// The length of a slice is the number of elements it contains.

// The capacity of a slice is the number of elements in the underlying array, counting from the first element in the slice.

// The length and capacity of a slice s can be obtained using the expressions len(s) and cap(s).

// You can extend a slice's length by re-slicing it, provided it has sufficient capacity. Try changing one of the slice operations in the example program to extend it beyond its capacity and see what happens.

package main

import "fmt"

func slicePrintln(slice []int) {
	if slice == nil {
		fmt.Println("nil")
	} else {
		fmt.Println("len ", len(slice), " cap ", cap(slice))
	}
}

var (
	a = make([]int, 5, 6)
)

func main() {

	a = append(a, 1)
	a = append(a, 2)
	a = append(a, 3)
	a = append(a, 4)
	a = append(a, 5)

	slicePrintln(a)

	b := a[1:]
	slicePrintln(b)

	c := b[1:3]

	slicePrintln(c)

}
