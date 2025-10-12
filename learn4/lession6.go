package main

import (
	"fmt"
	"runtime"
)

func main() {

	switch nam := "Nam"; nam {
	case "Nam":
		fmt.Println("Nguyen Huu Nam")
	default:
		fmt.Println("Not")
	}

	var goRunInWindows string

	switch runtime.GOOS {
	case "windows":
		goRunInWindows = "Yes go is running in windows"
	default:
		goRunInWindows = ""
	}

	fmt.Println(goRunInWindows)

	switch os := runtime.GOOS; os {
	case "windows":
		fmt.Println("Go is running in windows")
	case "MacOS":
		fmt.Println("Go is running in MacOS")
	case "Linux":
		fmt.Println("Go is running in Linux")
	default:
		fmt.Println("UNKNOWN")
	}
}
