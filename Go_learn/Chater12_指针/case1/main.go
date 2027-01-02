package main

import "fmt"

// 指针
// 指针是一种数据类型，用于存储某个变量的内存地址
//
//	&：获取变量的地址
func main() {
	a := 100

	//指针变量
	p := &a

	fmt.Println(a)
	fmt.Println(p)
}
