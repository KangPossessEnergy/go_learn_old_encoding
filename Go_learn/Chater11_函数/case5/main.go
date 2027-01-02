package main

import "fmt"

// 可变参数
// 如果一个函数需要接收不确定数量的参数，可以使用可变参数
func main() {

	fmt.Println(sum())

	// fmt.Println(sum(10))

	// fmt.Println(sum(10, 20))

	// fmt.Println(sum(10, 20, 30))
}

func sum(nums ...int) int {
	fmt.Println(nums)
	total := 0

	for _, num := range nums {
		total = total + num
	}
	return total
}
