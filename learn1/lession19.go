// Maps
// A map maps keys to values.

// The zero value of a map is nil. A nil map has no keys, nor can keys be added.

// The make function returns a map of the given type, initialized and ready for use.

package main

import (
	"fmt"
	"time"
)

type Student struct {
	name     string
	age      int
	birthDay time.Time
}

func (s *Student, year int, month time.Month, day int) setTime() {
	s.birthDay = time.Date(year, month, day, 0, 0, 0, 0, time.Local)
}

var (
	m map[string]Student = make(map[string]Student)
)

func main() {

	st1 := Student{name: "Nguyễn Hữu Nam", age: 23}
	setTime(&st1, 2002, 6, 6)

	fmt.Println("Name: ", st1.name)
	fmt.Println("Age: ", st1.age)
	fmt.Println("Birth day: ", st1.birthDay.Format(time.DateOnly))

	m["nam"] = st1

	st2 := Student{name: "Nguyễn Anh Đức", age: 20}
	setTime(&st2, 1999, 1, 6)

	m["duc"] = st2

	fmt.Println(m)

}
