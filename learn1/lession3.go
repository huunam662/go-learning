// Struct Fields
// Struct fields are accessed using a dot.

package main

import (
	"fmt"
	"math/big"
)

type Dev struct {
	name     string
	position string
	salary   *big.Float
}

func main() {

	dev := Dev{name: "Nam", position: "Backend golang", salary: big.NewFloat(1200000000)}

	fmt.Println(dev.salary.String())
}
