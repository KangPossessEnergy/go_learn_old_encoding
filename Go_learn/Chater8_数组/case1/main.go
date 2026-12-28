package main

import "fmt"

func main() {
	// case1()
	case2()

}

// 1 声明数组
func case1() {
	var numbers [5]int
	fmt.Println(numbers)
	fmt.Println(len(numbers))
}

// 2 数组的初始化
func case2() {
	// var nums [5]int = [5]int{10, 20, 30, 40, 50} // 完整初始化
	// var numbers = [5]int{10, 20, 30, 40, 50} //省略左侧的类型声明
	nums := [5]int{10, 20, 30, 40, 50} //函数内部，通常推荐这种写法
	fmt.Println(nums)

}
