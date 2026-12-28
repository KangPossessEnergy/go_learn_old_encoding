package main

import "fmt"

// 切片的基础语法
func main() {
	// case1()
	case2()
}

// 声明一个切片
func case1() {

	var nums []int

	fmt.Println(nums)        //[]
	fmt.Println(len(nums))   //0
	fmt.Println(cap(nums))   //0
	fmt.Println(nums == nil) //true

	/*
		len()：获取切片当前长度
		cap():获取切片当前容量
	*/
}

// 切片字面量初始化
func case2() {
	nums := []int{10, 20, 30, 40, 50}

	fmt.Println("切片内容：", nums)
	fmt.Println("切片的长度:", len(nums))
	fmt.Println("切片容量：", cap(nums))
}

func case3() {

}
