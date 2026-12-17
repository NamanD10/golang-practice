package main 

import "fmt"

//This is how we define the function in Golang 
func add(x int, y int) int {
	return x + y
}

func main () {
	fmt.Println(add(42, 38))
}