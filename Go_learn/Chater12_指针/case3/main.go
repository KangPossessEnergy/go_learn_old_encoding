package main

import "fmt"

// 解引用运算符 *
func main() {
	case1()
	// case2()
}

// 在表达式中，*p 表示访问指针所指向的变量，这个操作叫作解引用（Dereference）。
func case1() {
	a := 100
	p := &a
	fmt.Println(*p) //100
}

// 通过解引用可以读取原变量，也可以修改原变量。
func case2() {
	a := 100
	p := &a

	fmt.Println("修改前：", a)

	*p = 200
	fmt.Println("修改后：", a)
}
