// Range
// The range form of the for loop iterates over a slice or map.

// When ranging over a slice, two values are returned for each iteration. The first is the index, and the second is a copy of the element at that index.

package main

import "fmt"

var (
	a = []int{1, 12, 13, 123, 534, 4352, 23, 32}
)

func main() {

	for i, v := range a {
		fmt.Printf("index %d value %v\n\n", i, v)
	}

}
