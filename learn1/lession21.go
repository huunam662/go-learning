package main

import "fmt"

type LC struct {
	level, score int
}

var (
	m = map[string]LC{
		"hello": {level: 0, score: 5},
	}
)

func main() {
	fmt.Println(m)
	fmt.Println(m["hello"].score)
}
