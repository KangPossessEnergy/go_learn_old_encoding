package main

import "fmt"

// 为什么要学指针？
func main() {
	case1()
}

func case1() {
	money := 100
	changeMoney(money)

	fmt.Println(money)
}

func changeMoney(money int) {
	money = 200
}
