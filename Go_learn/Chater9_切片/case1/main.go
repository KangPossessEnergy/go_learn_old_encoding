package main

import "fmt"

func main() {
	case1()
}

// 1 切片的定义
func case1() {
	// var 变量名 [] 数据类型

	var nums []int
	var names []string

	var prices []float64

	var data []byte
	fmt.Println("切片1", nums)
	fmt.Println("切片2", names)
	fmt.Println("切片3", prices)
	fmt.Println("切片4", data)

	//声明切片时直接初始化。
	nums1 := []int{10, 20, 30}
	name1 := []string{"张三", "李四", "王五"}
	prices1 := []float64{19.9, 29.9, 39.9}
	fmt.Println(nums1)
	fmt.Println(name1)
	fmt.Println(prices1)

	//动态追加元素
	nums5 := []int{10, 20, 30}

	nums5 = append(nums5, 40)
	nums5 = append(nums5, 50)
	fmt.Println(nums5)
}
