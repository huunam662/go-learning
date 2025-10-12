package main

import "fmt"

func test() string {

	defer func() {
		fmt.Println("print Defer before print NAM") // 2
	}()

	fmt.Println("FIRST") // 1

	return "NAM" // 3
}

func main() {

	// timeInHCM, _ := time.LoadLocation("Asia/Ho_Chi_Minh")

	// fmt.Println(timeInHCM.String())

	// timeNowAtZone := time.Now().In(timeInHCM)

	// fmt.Println(timeNowAtZone.Format("02/01/2006 15:04:05"))

	// fmt.Println("Bắt đầu chương trình") //1

	// defer func() {
	// 	fmt.Println("End.") //2
	// }()

	// panic("Có lỗi nghiêm trọng xảy ra!") //3

	testRun := test()

	fmt.Println(testRun)

}
