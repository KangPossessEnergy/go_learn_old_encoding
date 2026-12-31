package main

import (
	"fmt"
	"slices"
)

func main() {
	// case1()
	// case2()
	// case3()
	// case4()
	// case5()
	case6()
}

/*
使用copy复制切片
copy(dst, src):用于将一个切片中的元素复制到另一个切片中
*/
func case1() {
	src := []int{10, 20, 30}

	dst := make([]int, len(src))

	count := copy(dst, src)

	fmt.Println("源切片：", src)
	fmt.Println("目标切片：", dst)
	fmt.Println("复制数量：", count)

	dst[0] = 999

	fmt.Println("修改后的源切片：", src)
	fmt.Println("修改后的目标切片：", dst)

	//由于 dst 拥有独立的底层数组，因此修改 dst 的元素不会影响 src
}

// 删除切片中的元素
func case2() {
	nums := []int{10, 20, 30}

	//删除第一个元素
	nums = nums[1:]
	// fmt.Println(nums)

}
func case3() {
	nums := []int{10, 20, 30}

	//删除最后一个元素
	nums = nums[:len(nums)-1]
	fmt.Println(nums)
}

func case4() {
	nums := []int{10, 20, 30, 40, 50}

	//假设需要删除下标为 2 的元素。
	index := 2

	nums = append(nums[:index], nums[index+1:]...)
	fmt.Println(nums)
}

// 查找切片中的元素
func case5() {
	//判断用户ID是否存在

	userIDs := []int{1001, 1002, 1003, 1004}

	targetID := 1003

	found := false

	for _, id := range userIDs {
		if id == targetID {
			found = true
			break
		}
	}

	fmt.Println(found)

}

// 从 Go 1.21 开始，标准库提供了 slices 包，封装了许多常见的切片操作。
func case6() {
	nums := []int{30, 10, 50, 20, 40}

	// 判断元素是否存在
	fmt.Println(slices.Contains(nums, 20)) //true

	// 查找元素下标
	fmt.Println(slices.Index(nums, 50)) //2

	// 升序排序
	slices.Sort(nums)
	fmt.Println(nums) //[10 20 30 40 50]

	// 删除下标为 2 的元素
	nums = slices.Delete(nums, 2, 3)
	fmt.Println(nums) //[10 20 40 50]

	// 插入元素
	nums = slices.Insert(nums, 2, 30)
	fmt.Println(nums) //[10 20 30 40 50]

	// 反转切片
	slices.Reverse(nums)
	fmt.Println(nums) //[50 40 30 20 10]

	// 复制切片
	newNums := slices.Clone(nums)
	fmt.Println(newNums) //[50 40 30 20 10]
}
