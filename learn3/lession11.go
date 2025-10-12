package main

import "fmt"

var (
	x   int     = 10
	y   int     = 20
	b   bool    = true
	s   string  = "Nam"
	f32 float32 = 12.3
	f64 float64 = 12312412.3
)

func main() {
	fmt.Printf("\nx Type %T, x Value %v", x, x)
	fmt.Printf("\ny Type %T, y Value %v", y, y)
	fmt.Printf("\nb Type %T, b Value %v", b, b)
	fmt.Printf("\ns Type %T, s Value %v", s, s)
	fmt.Printf("\nf32 Type %T, f32 Value %v", f32, f32)
	fmt.Printf("\nf64 Type %T, f64 Value %v", f64, f64)
}
