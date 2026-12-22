package main

import "fmt"

func GetUserTable(userID uint64) string {
	tableIndex := userID % 16

	return fmt.Sprintf("user_%02d", tableIndex)
}

// test code
func main() {
	fmt.Println(GetUserTable(1001))
	fmt.Println(GetUserTable(1002))
	fmt.Println(GetUserTable(1016))
}
