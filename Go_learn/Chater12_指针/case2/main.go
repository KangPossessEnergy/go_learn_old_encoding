package main

import "fmt"

func main() {
	// case1()
	// case2()
	case3()
}

// &：用于获取变量的内存地址
func case1() {
	a := 100

	fmt.Println(&a)

}

// *T：指向T类型变量的指针
func case2() {
	//声明一个指向int类型变量的指针
	var p *int

	fmt.Println(p)
}

//

func case3() {
	age := 18
	name := "张三"
	enabled := true

	var agePtr *int = &age
	var namePtr *string = &name
	var enabledPtr *bool = &enabled

	fmt.Printf("%T\n", agePtr)
	fmt.Printf("%T\n", namePtr)
	fmt.Printf("%T\n", enabledPtr)
}
