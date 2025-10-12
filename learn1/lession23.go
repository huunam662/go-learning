// Exercise: Maps
// Implement WordCount. It should return a map of the counts of each “word” in the string s. The wc.Test function runs a test suite against the provided function and prints success or failure.

// You might find strings.Fields helpful.

package main

import "fmt"

func StringCount(s string) map[string]int {
	if s == "" {
		return nil
	} else {
		return map[string]int{"x": 1}
	}
}

func main() {
	fmt.Println(StringCount("hello world"))
}
