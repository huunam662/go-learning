package main

import (
	"fmt"
	"math/big"
)

var c, py, golang, java bool

func main() {

	var i int
	var i8 int8
	var i16 int16
	var i32 int32
	var i64 int64
	var bi big.Int = *big.NewInt(21312412)
	var f float32
	var d float64
	var bd big.Float = *big.NewFloat(13214212.23)
	var s string

	fmt.Println(i, i8, i16, i32, i64, bi, f, d, bd, s, c, py, golang, java)

}
