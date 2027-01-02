package main

import "fmt"

func changeMoney(money *int) {
	*money = 200
}

// 仅仅增加了几个符号，就实现了对原变量的修改。
func main() {

	money := 100

	changeMoney(&money)

	fmt.Println(money)

}
