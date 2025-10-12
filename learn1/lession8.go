// Slices are like references to arrays
// A slice does not store any data, it just describes a section of an underlying array.

// Changing the elements of a slice modifies the corresponding elements of its underlying array.

// Other slices that share the same underlying array will see those changes.

package main

import "fmt"

func main() {

	var a = []string{"Name", "Hoang", "Duc", "Minh"}
	var b = a[0:3] // "Name", "Hoang", "Duc"
	var c = b[1:2] // "Hoang"

	c[0] = "Nguyen"

	fmt.Println("a: ", a) // "Name", "Hoang", "Duc"
	fmt.Println("b: ", b) // "Name", "Hoang", "Duc"
	fmt.Println("c: ", c) // "Hoang"

	c[0] = "Nguyen"

	fmt.Println("c: ", c) //

}
