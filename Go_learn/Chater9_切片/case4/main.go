package main

import "fmt"

func main() {

	case1()
	case2()
}

// 切片截取
// 基本语法：slice[start:end]   采用左闭右开
func case1() {

	nums := []int{10, 20, 30, 40, 50}
	fmt.Println(nums)

	nums1 := nums[1:4] // 获取索引 1 到 3
	fmt.Println(nums1) // [20 30 40]

	nums2 := nums[:3]  //获取前3个元素
	fmt.Println(nums2) //[10 20 30]

	nums3 := nums[2:]  //从索引2开始截取
	fmt.Println(nums3) //[30 40 50]

	nums4 := nums[:]   //获取全部元素
	fmt.Println(nums4) //[10 20 30 40 50]

	nums5 := nums[:0]  //将长度截取为0
	fmt.Println(nums5) //[]

	nums6 := nums[len(nums)-2:] //获取最后两个元素
	fmt.Println(nums6)          //[40 50]

}

func case2() {
	nums := []int{10, 20, 30, 40, 50}

	sub := nums[1:3]

	fmt.Println(sub)      //获取索引1到2 [20 30]
	fmt.Println(len(sub)) //2
	fmt.Println(cap(sub)) //4

}
