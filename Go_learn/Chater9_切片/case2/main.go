package main

import "fmt"

// 切片的基础语法
func main() {
	case1()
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
