package main

import "fmt"

// Go函数参数传递原理
func main() {
	//Go语言中的函数参数传递全部都是值传递

	num := 10
	change(num)

	fmt.Println(num) //10
}

func change(num int) {
	num = 100
	fmt.Println(num) //100
}
