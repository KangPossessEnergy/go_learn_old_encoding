package main

import "fmt"

// 访问和修改切片元素
func main() {
	case1()
}

func case1() {
	nums := []int{10, 20, 30, 40}

	fmt.Println(nums[0])
	fmt.Println(nums[1])
	fmt.Println(nums[2])

	nums[1] = 200
	fmt.Println(nums)

	//访问最后一个元素
	// last := nums[len(nums)-1]

	//实际开发中,需要考虑切片为空的情况。否则可能发生下标越界。
	if len(nums) > 0 {
		last := nums[len(nums)-1]
		fmt.Println(last)
	}

}
