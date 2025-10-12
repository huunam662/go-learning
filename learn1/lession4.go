// Pointers to structs
// Struct fields can be accessed through a struct pointer.

// To access the field X of a struct when we have the struct pointer p we could write (*p).X. However, that notation is cumbersome, so the language permits us instead to write just p.X, without the explicit dereference.

package main

import "fmt"

type Number struct {
	a int
	b float64
}

func main() {

	number := Number{10, 23.5}

	fmt.Println("Number of a: ", number.a)
	fmt.Println("Number of b: ", number.b)

	numberPointer := &number
	numberPointer.a = 100

	fmt.Println("\n\n--------------------------------")
	fmt.Println("Number of a After change by pointer: ", *numberPointer.a)

}
