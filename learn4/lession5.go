package main

import "fmt"

func main() {

	n := 10

	for i := 0; i < n; i++ {
		fmt.Println(i)
		if v := i * 10; v > 30 {
			fmt.Println("v:", v)
			break
		}
	}

}
