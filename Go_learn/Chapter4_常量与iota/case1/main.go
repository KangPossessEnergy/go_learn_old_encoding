package main

import "fmt"

func main() {

	case1()
	case2()
}

// 1 从实际业务出发
func case1() {

	var maxBorrowCount int = 5
	var borrowDays int = 14
	var pageSize int = 20
	var version string = "1.0.0"

	fmt.Println(maxBorrowCount)
	fmt.Println(borrowDays)
	fmt.Println(pageSize)
	fmt.Println(version)
}

// 2 对于程序中预先确定、不允许重新赋值的值，可以使用常量。
func case2() {

	const maxBorrowCount = 5
	const borrowDays = 14
	const pageSize = 20
	const version = "1.0.0"

	// maxBorrowCount = 100

}
