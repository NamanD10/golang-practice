package main

import "fmt"

//A slice can also be made using the built in make function; this is how we create dynamically sized array 
func main() {
	//The make function allocates a zeroed array and returns a slice that refer to that array
	a := make([]int, 5)
	printSlice("a", a)

	//To specify capacity of using make function give a third argument 
	b := make([]int, 0, 5)
	printSlice("b", b)

	c := b[:2]
	printSlice("c", c)

	d := c[2:5]
	printSlice("d", d)
}

func printSlice(s string, x []int) {
	fmt.Printf("%s len=%d cap=%d %v\n",
		s, len(x), cap(x), x)
}