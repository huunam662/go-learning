// Map literals
// Map literals are like struct literals, but the keys are required.

package main

type Student struct {
	name string
	age  int
}

var (
	m = map[Student]string{
		Student{
			name: "Nguyễn Hữu Nam", age: 23,
		}: "Nam",
	}
)

func main() {

	names := m[Student{name: "Nguyễn Hữu Nam", age: 23}]
	println(names)

}
