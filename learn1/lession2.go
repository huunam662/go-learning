// Structs
// A struct is a collection of fields.

package main

import (
	"fmt"
	"time"
)

type Student struct {
	name     string
	age      int
	gender   string
	birthDay time.Time
}

func main() {

	student := Student{name: "Nguyễn Hữu Nam", age: 23, gender: "Nam"}
	student.birthDay = time.Date(2002, 06, 06, 0, 0, 0, 0, time.Local)

	fmt.Println("student Name: ", student.name)
	fmt.Println("student Name: ", student.age)
	fmt.Println("student Name: ", student.gender)
	fmt.Println("student Name: ", student.birthDay.Format("yyyy-MM-dd"))

	studentPointer := &student

	studentPointer.name = "Hữu Nam"
	studentPointer.age = 18

	fmt.Println("\n------------------")
	fmt.Println("student Name: ", student.name)
	fmt.Println("student Name: ", student.age)

}
