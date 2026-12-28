package main

import "fmt"

// 切片的基础语法
func main() {
	// case1()
	// case2()
	// case3()
	case4()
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

// 使用make创建切片
func case3() {

	//1 指定长度
	// nums := make([]int, 3)

	// fmt.Println("切片内容：", nums)
	// fmt.Println("切片的长度:", len(nums))
	// fmt.Println("切片容量：", cap(nums))

	//2 指定长度和容量
	// nums := make([]int, 3, 5)

	// fmt.Println(nums)
	// fmt.Println(len(nums))
	// fmt.Println(cap(nums))

	//3 长度为 0，提前分配容量
	// nums := make([]int, 0, 5)

	// fmt.Println(nums)
	// fmt.Println(len(nums))
	// fmt.Println(cap(nums))

}

// 后端开发中非常常见的写法。
func case4() {
	//当我们能够预估数据量时，提前分配容量，可以减少后续扩容和数据复制的开销。
	userIDs := make([]int, 0, 100)

	for i := 1; i <= 100; i++ {
		userIDs = append(userIDs, i)
	}

	fmt.Println(userIDs)

}
