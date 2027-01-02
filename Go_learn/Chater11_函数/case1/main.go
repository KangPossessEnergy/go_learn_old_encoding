package main

import "fmt"

// 一.为什么需要函数？
func main() {

	//函数调用
	res := add(10, 20)
	fmt.Println(res)
}

// 函数声明
func add(a int, b int) int {
	return a + b
}
