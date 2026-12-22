package main

import "fmt"
func add (x, y int) int {
	return x + y
}
func main() {
	defer fmt.Println("world")
	fmt.Println(add(7, 8))
	fmt.Println("hello")
}