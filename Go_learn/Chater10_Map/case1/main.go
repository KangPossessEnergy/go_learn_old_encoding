package main

import (
	"fmt"
)

// Map 是 Go 语言内置的一种键值对（Key-Value）数据结构。
func main() {

	// case1()
	// case2()
	// case3()
	// case4()
	case5()
}

/*
基本语法:map[keyType]ValueType

KeyType 表示键的数据类型
ValueType 表示值的数据类型
*/
func case1() {
	users := map[int]string{
		1001: "张三",
		1002: "李四",
		1003: "王五",
		1004: "赵六",
	}

	fmt.Println(users[1001])

}

// 使用 var 声明
func case2() {
	var users map[int]string

	fmt.Println(users)
	fmt.Println(len(users))
	fmt.Println(users == nil)

	// users[1001] = "zs" 报错，panic: assignment to entry in nil map

}

// 使用make 初始化
func case3() {
	users := make(map[int]string)

	users[1001] = "张三"
	users[1002] = "李四"
	users[1003] = "王五"

	fmt.Println(users)
	fmt.Println(len(users))
	fmt.Println(users == nil)

}

// 使用字面量初始化
func case4() {
	users := map[int]string{
		1001: "张三",
		1002: "李四",
		1003: "王五",
	}

	fmt.Println(users)
	fmt.Println(users[1001])

	userStatus := map[int]string{
		0: "未激活",
		1: "正常",
		2: "已禁用",
		3: "已注销",
	}

	fmt.Println(userStatus)
}

// 指定初始容量
func case5() {

	users := make(map[int]string, 1000)

	fmt.Println(len((users))) //0

	users[1001] = "张三"

	fmt.Println(len(users)) //1

}
