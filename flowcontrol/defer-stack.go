package main 

import "fmt"

//Defer calls are pushed into a stack, when a function returns, its deferred calls are returned int the LIFO order
 
func main() {
	fmt.Println("counting")

	for i := 0; i < 10; i++ {
		defer fmt.Println(i)
	}

	fmt.Println("done")
}