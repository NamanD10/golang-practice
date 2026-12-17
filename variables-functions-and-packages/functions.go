package main 

import "fmt"

//This is how we define the function in Golang 
func add(x int, y int) int {
	return x + y
}

//When two or more function parameter share a type we can choose to omit the type from every but last parameter, like this
func addOneType(x, y int) int {
	return x + y
}

//A function can return as many values as needed
func swap(x, y string) (string, string) {
	return y, x
}

func main () {
	fmt.Println(add(42, 38))
	fmt.Println(add(223, 355))
	a, b := swap("hello", "world")
	fmt.Println(a, b)
}