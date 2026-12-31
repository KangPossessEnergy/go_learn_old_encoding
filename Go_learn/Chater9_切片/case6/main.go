package main

import "fmt"

func main() {
	case1()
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
