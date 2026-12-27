package main

import "fmt"

func main() {

	case1() //为什么需要条件判断
	case2()
}

/*
假设现在有一个用户提现的需求。
● 提现金额必须大于 0。
● 提现金额不能超过账户余额。
● 满足以上条件，允许提现。
*/
func case1() {
	balance := 1000
	amount := 800 //金额

	if amount <= 0 {
		fmt.Println("提现金额必须大于0")
	} else if amount > balance {
		fmt.Println("账户余额不足")
	} else {
		fmt.Println("允许提现")
	}
}

func case2() {
	age := 18
	if age > 18 {
		fmt.Println("成年人")
	}
}
