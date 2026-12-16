// 图书管理系统基础业务设计
package main

import "fmt"

// 系统基本信息
const (
	AppName    = "图书管理系统"
	AppVersion = "1.0.0"
)

// 默认业务规则
const (
	DefaultMaxBorrowCount = 5
	DefaultBorrowDays     = 14
	DefaultPageSize       = 20
	MaxPageSize           = 100
)

// 图书状态类型
type BookStatus uint8

// 图书状态，未来可能持久化到数据库
const (
	BookUnknown   BookStatus = 0
	BookAvailable BookStatus = 1
	BookBorrowed  BookStatus = 2
	BookReserved  BookStatus = 3
)

// 用户类型
type UserRole uint8

const (
	RoleUnknown UserRole = 0
	RoleReader  UserRole = 1
	RoleAdmin   UserRole = 2
)

// 在程序内部使用的菜单操作
type MenuAction uint8

const (
	MenuExit MenuAction = iota
	MenuListBooks
	MenuBorrowBook
	MenuReturnBook
)

func main() {

	//用户信息
	userName := "张三"
	userRole := RoleReader
	borrowedCount := 2

	//图书信息
	bookName := "Go语言程序设计"
	bookStatus := BookAvailable

	//输出系统信息
	fmt.Println("===== 系统信息 =====")
	fmt.Println("系统名称：", AppName)
	fmt.Println("系统版本：", AppVersion)
	// 输出用户信息
	fmt.Println("===== 用户信息 =====")
	fmt.Println("用户名：", userName)
	fmt.Println("用户角色：", userRole)
	fmt.Println("已借阅数量：", borrowedCount)
	fmt.Println("最大借阅数量：", DefaultMaxBorrowCount)
	fmt.Println("剩余可借数量：",
		DefaultMaxBorrowCount-borrowedCount)

	// 输出图书信息
	fmt.Println("===== 图书信息 =====")
	fmt.Println("图书名称：", bookName)
	fmt.Println("当前状态：", bookStatus)
	fmt.Println("是否可以借阅：", bookStatus == BookAvailable)

	// 模拟借阅成功
	bookStatus = BookBorrowed
	borrowedCount = borrowedCount + 1

	fmt.Println("===== 借阅成功 =====")
	fmt.Println("借阅期限：", DefaultBorrowDays, "天")
	fmt.Println("借阅后图书状态：", bookStatus)
	fmt.Println("当前借阅数量：", borrowedCount)
	fmt.Println("剩余可借数量：",
		DefaultMaxBorrowCount-borrowedCount)

	// 输出菜单
	fmt.Println("===== 系统菜单 =====")
	fmt.Println(MenuExit, "退出系统")
	fmt.Println(MenuListBooks, "查询图书")
	fmt.Println(MenuBorrowBook, "借阅图书")
	fmt.Println(MenuReturnBook, "归还图书")
}
