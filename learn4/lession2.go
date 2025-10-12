package main

import "fmt"

func main() {

	var sum int = 1

	for ; sum < 2000; {
		sum += sum
		fmt.Println("Result multiply sum in loop:", sum)
	}

	fmt.Println("Last result", sum)

}
