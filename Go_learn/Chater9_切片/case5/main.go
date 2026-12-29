package main

import "fmt"

// 切片的常用操作
func main() {

	// case1()
	// case2()
	// case3()
	case4()

}

// 使用append添加元素
func case1() {
	//添加单个元素
	nums := []int{10, 20, 30}

	nums = append(nums, 40)

	fmt.Println(nums) //[10 20 30 40]
}

// 添加多个元素
func case2() {
	nums := []int{10, 20, 30}
	nums = append(nums, 40, 50, 60)
	fmt.Println(nums) //[10 20 30 40 50 60]
}

// 合并两个切片
func case3() {

	a := []int{1, 2, 3}
	b := []int{4, 5, 6}

	a = append(a, b...) //这里的 ... 表示将切片中的元素展开，作为多个参数传入。 可以理解为： a = append(a, 4, 5, 6)
	fmt.Println(a)      //[1 2 3 4 5 6]

}

// 遍历切片
func case4() {

	//第一种方式：普通for循环
	nums := []int{10, 20, 30}

	for i := 0; i < len(nums); i++ {
		fmt.Println(i, nums[i])
	}

	//第二种方式：for range
	names := []string{"张三", "李四", "王五"}

	for index, value := range names {
		fmt.Println(index, value)
	}

}
