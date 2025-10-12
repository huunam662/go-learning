// Struct Literals
// A struct literal denotes a newly allocated struct value by listing the values of its fields.

// You can list just a subset of fields by using the Name: syntax. (And the order of named fields is irrelevant.)

// The special prefix & returns a pointer to the struct value.

package main

import (
	"fmt"
)

type Number struct {
	a int
	b float64
}

var (
	number = Number{10, 23.5}
)

func main() {

	fmt.Println("Number of a: ", number.a)
	fmt.Println("Number of b: ", number.b)

}
