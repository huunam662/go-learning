package main

import (
	"fmt"
	"time"
)

func main() {

	switch day := time.Now().Day() + 5; day {
	case 12:
		fmt.Printf("%v", 12)
	case 11:
		fmt.Printf("%v", 11)
	case 13:
		fmt.Printf("%v", 13)
	case 17:
		fmt.Printf("%v", 17)
	default:
	}

}
