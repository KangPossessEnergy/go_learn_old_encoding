package main

import "fmt"

func main() {

	case1()
	case2()
	case3()
	case4()
	case5()
	case6()
	case7()
	case8()
	case9()
}

func case1() {

	//保存一个用户的信息
	var name string = "张三"
	var age int = 25
	var isStudent bool = true

	fmt.Println(name, age, isStudent)

}

func case2() {
	//1 标准变量声明
	var name string = "Golang"
	var age int = 18
	fmt.Println(name)
	fmt.Println(age)
}

func case3() {
	//2 声明变量但不赋初始值
	var name string
	var age int
	var price float64
	var isActive bool

	fmt.Printf("name: %q\n", name)
	fmt.Println("age:", age)
	fmt.Println("price:", price)
	fmt.Println("isActive:", isActive)

}

func case4() {
	fmt.Println("case4")
	var (
		name     string  = "张三"
		age      int     = 25
		salary   float64 = 10000.00
		isActive bool    = true
	)
	fmt.Println(name, age, salary, isActive) //张三 25 10000 true
}

func case5() {
	fmt.Println("case5")

	name := "Golang"
	_ = name
	fmt.Println(name) //Golang
}

func case6() {
	fmt.Println("case6:")
	productName := "运动鞋"

	var price float64 = 199.0
	quantity := 10
	adCost := 500.0

	//计算成交金额
	gmv := price * float64(quantity)

	//计算投放ROI
	roi := gmv / adCost

	fmt.Println("商品名称:", productName)
	fmt.Println("商品单价:", price)
	fmt.Println("购买数量:", quantity)
	fmt.Println("广告消耗:", adCost)

	fmt.Printf("GMV: %.2f 元\n", gmv)
	fmt.Printf("ROI: %.2f\n", roi)
}

func case7() {
	a := 100
	b := 3.14
	c := "Hello Go"
	d := false
	fmt.Printf("%T\n", a)
	fmt.Printf("%T\n", b)
	fmt.Printf("%T\n", c)
	fmt.Printf("%T\n", d)
}

func case8() {
	var a int

	b := 10

	a = b
	b = 20

	fmt.Println(a) //10
	fmt.Println(b) //20
}

func case9() {

	// 1. 标准变量声明：指定变量类型和初始值
	var userID int = 1001
	var userName string = "张三"

	// 2. 类型推断：由 Go 编译器自动推断类型
	var userAge = 25
	var userBalance = 999.99

	// 3. 短变量声明：省略 var 和数据类型
	isMember := true

	// 打印用户信息
	fmt.Println("========== 用户信息 ==========")

	fmt.Printf("用户ID：%d\n", userID)
	fmt.Printf("用户姓名：%s\n", userName)
	fmt.Printf("用户年龄：%d\n", userAge)
	fmt.Printf("用户余额：%.2f 元\n", userBalance)
	fmt.Printf("是否为会员：%t\n", isMember)
}
