package main

import "fmt"

func main() {

	var numbers = []int{1, 2, 3, 4, 5, 6}

	var bools = []bool{true, false, true, false, true, true}

	var strings = []string{"Nguyen", "Huu", "Nam"}

	fmt.Println(numbers)
	fmt.Println(bools)
	fmt.Println(strings)

	var numberBool = []struct {
		number int
		b      bool
	}{
		{number: 10, b: true},
		{number: 10 * 2, b: false},
		{number: 10 * 3, b: true},
		{number: 10 * 4, b: false},
		{number: 10 * 5, b: true},
		{number: 10 * 6, b: false},
	}

	fmt.Println(numberBool)

}
