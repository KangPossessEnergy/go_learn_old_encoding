package main

import (
	"fmt"
	"sort"
)

// Map的遍历
func main() {
	/*
		for key, value := range m {
			//处理数据
		}
	*/

	// case1()
	// case2()
	case3()
}

// 遍历用户信息
func case1() {
	users := map[int]string{
		1001: "张三",
		1002: "李四",
		1003: "王五",
	}

	for id, name := range users {
		fmt.Printf("用户ID:%d,用户名:%s\n", id, name)
	}

}

func case2() {
	users := map[int]string{
		1001: "张三",
		1002: "李四",
		1003: "王五",
	}
	//只遍历key
	for id := range users {
		fmt.Println(id)
	}
	//只遍历 Value
	for _, name := range users {
		fmt.Println(name)
	}
}

// 如何实现有序遍历
func case3() {
	//实际业务中经常需要按照用户 ID 或商品 ID 排序后返回结果。

	users := map[int]string{
		1003: "王五",
		1001: "张三",
		1004: "赵六",
		1002: "李四",
	}

	//1 创建切片保存用户ID
	ids := make([]int, 0, len(users))

	//2 获取所有key
	for id := range users {
		ids = append(ids, id)
	}

	//3 对用户ID排序
	sort.Ints(ids)

	//4 按照排序后的ID查询用户

	for _, id := range ids {
		fmt.Println(id, users[id])
	}

}
