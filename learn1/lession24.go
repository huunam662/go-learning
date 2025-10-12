// Function values
// Functions are values too. They can be passed around just like other values.

// Function values may be used as function arguments and return values.

package main

import "fmt"

func cal(fNum func(float64, float64) float64) float64 {
	return fNum(10, 5)
}

func main() {

	logic := func(a, b float64) float64 {
		return a + b
	}

	fmt.Println(cal(logic))

	fmt.Println(logic(3, 7))

}
