package main

import "fmt"

func addFloat(x, y int, b float32) float32 {
	return float32(x+y) + b
}

func main() {
	fmt.Println(addFloat(3, 4, 3.5))
}
