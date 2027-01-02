package main

import "fmt"

// Map的增删改查
func main() {

	// case1()
	// case2()
	// case3()
	// case4()
	// case5()
	// case6()
	// case7()
	case8()
}

// 新增元素
func case1() {
	users := make(map[int]string)

	users[1001] = "张三"
	users[1002] = "李四"

	fmt.Println(users)
}

// 修改元素
func case2() {
	users := map[int]string{
		1001: "张三",
		1002: "李四",
	}

	users[1001] = "张三丰"

	fmt.Println(users)
}

// 查询元素
func case3() {
	users := map[int]string{
		1001: "张三",
		1002: "李四",
	}
	name := users[1001]

	fmt.Println(name)
}

// 判断key是否存在
func case4() {
	stock := map[int]int{
		101: 10,
		102: 5,
		103: 0,
	}

	count, ok := stock[103]
	fmt.Println(count) //0
	fmt.Println(ok)    //true

}

func case5() {
	stock := map[int]int{
		101: 10,
		102: 5,
		103: 0,
	}
	bookID := 101

	count, ok := stock[bookID]

	if !ok {
		fmt.Println("图书不存在")
	} else if count == 0 {
		fmt.Println("图书已借完")
	} else {
		fmt.Println("当前库存", count)
	}
}

// 删除元素
func case6() {
	users := map[int]string{
		1001: "张三",
		1002: "李四",
		1003: "王五",
	}

	delete(users, 1002)

	fmt.Println(users)
	fmt.Println(len(users))

	// 删除不存在的 Key
	delete(users, 9999)

	fmt.Println(users)

	if _, ok := users[1001]; ok {
		delete(users, 1001)
		fmt.Println("删除成功")
	} else {
		fmt.Println("用户不存在")
	}

}

// 获取Map长度
func case7() {
	users := map[int]string{
		1001: "张三",
		1002: "李四",
		1003: "王五",
	}
	fmt.Println(len(users))

}

// 清空Map
func case8() {
	users := map[int]string{
		1001: "张三",
		1002: "李四",
	}

	clear(users)

	fmt.Println(users)
	fmt.Println(len(users))
	fmt.Println(users == nil)
}
