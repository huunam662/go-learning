package main

import "fmt"

func split(val int) (x, y int) {
	x = val * 2 / 5
	y = val / 2
	return
}

func main() {

	fmt.Println(split(10))

}
