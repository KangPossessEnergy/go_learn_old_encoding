package main

import "fmt"

func main() {
	case1()
}

func case1() {
	//1 保存一个用户的信息
	var name string = "张三"
	var age int = 25
	var isStudent bool = true

	//Println：Go语言中，用来在控制台打印内容，并且自动换行的函数
	fmt.Println(name, age, isStudent)

}
