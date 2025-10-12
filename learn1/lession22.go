// Map literals continued
// If the top-level type is just a type name, you can omit it from the elements of the literal.

package main

import "fmt"

func main() {

	m := map[string]int{
		"Nam": 22,
		"Huu": 23,
	}

	fmt.Println(m)
	fmt.Println(m["Nam"])

	delete(m, "Huu")
	v, ok := m["Huu"]
	if ok {
		fmt.Println("Found ", v)
	} else {
		fmt.Println("Not found")
	}

}
