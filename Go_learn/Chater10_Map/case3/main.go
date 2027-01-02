package main

import "fmt"

// Map的遍历
func main() {
	/*
		for key, value := range m {
			//处理数据
		}
	*/

	case1()
	case2()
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
