package main

import "fmt"

func add(a, b int) int {
	return a + b
}
func main() {

	fn := add
	res := fn(10, 20)

	fmt.Println(res)
	fmt.Printf("%T\n", fn)

}
