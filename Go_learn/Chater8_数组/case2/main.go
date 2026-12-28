package main

import "fmt"

// 数组的基本操作
func main() {

	// case1()
	// case2()
	// case3()
	case4()

}

// 1 访问和修改数组元素
func case1() {
	books := [3]string{
		"Go语言程序设计",
		"深入理解计算机系统",
		"MySQL必知必会",
	}

	//查询元素
	fmt.Println(books[0])
	fmt.Println(books[1])
	fmt.Println(books[2])

	//修改元素
	books[1] = "Go语言高级编程"

	fmt.Println(books)

	//访问第一个元素
	fmt.Println(books[0])
	//访问最后一个元素
	fmt.Println(books[len(books)-1])
}

// 2 获取数组长度和容量
func case2() {
	//len()：获取长度
	//cap()：获取容量

	nums := [5]int{10, 20}

	fmt.Println("数组内容", nums)
	fmt.Println("数组长度", len(nums))
	fmt.Println("数组容量", cap(nums))

}

// 普通for循环遍历
func case3() {

	scores := [5]int{85, 90, 78, 95, 88}

	for i := 0; i < len(scores); i++ {
		fmt.Printf("索引：%d,分数:%d\n", i, scores[i])
	}

	// for range 遍历
	for index, score := range scores {
		fmt.Printf("索引：%d,分数:%d\n", index, score)
	}

}

// for range 遍历
func case4() {
	scores := [5]int{85, 90, 78, 95, 88}
	// for range 遍历
	for index, score := range scores {
		fmt.Printf("索引：%d,分数:%d\n", index, score)
	}

	//如果只需要元素值，可以使用 _ 忽略索引。
	for _, value := range scores {
		fmt.Println(value)
	}

	//如果只需要索引，可以省略第二个变量。
	for index := range scores {
		fmt.Println(index)
	}

}
