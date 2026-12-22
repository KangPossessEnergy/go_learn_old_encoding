package main

import "fmt"

type User struct {
	ID     int64
	Status int
}

func main() {
	test2()
}

func test1() {
	a := 10
	p := &a
	fmt.Println(a)  //10
	fmt.Println(p)  //0x41fe17ad00d8 一个内存地址
	fmt.Println(*p) //10
}

func test2() {
	users := map[int]User{
		1: {ID: 1, Status: 1},
	}
	user, ok := users[1]

	if ok {
		user.Status = 0
		users[1] = user
	}
	fmt.Println(user)
	fmt.Println(ok)
}
