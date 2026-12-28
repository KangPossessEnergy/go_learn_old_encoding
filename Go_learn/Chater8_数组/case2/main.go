package main

import "fmt"

// 数组的基本操作
func main() {

	case1()

}

// 1 访问和修改数组元素
func case1() {
	books := [3]string{
		"Go语言程序设计",
		"深入理解计算机系统",
		"MySQL必知必会",
	}

	//查询元素
	fmt.Println(books[0])
	fmt.Println(books[1])
	fmt.Println(books[2])

	//修改元素
	books[1] = "Go语言高级编程"

	fmt.Println(books)

	//访问第一个元素
	fmt.Println(books[0])
	//访问最后一个元素
	fmt.Println(books[len(books)-1])
}
