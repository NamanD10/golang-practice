package main

import "fmt"

//Struct is a collection of values
type Vertex struct {
	X int
	Y int
}

//A struct field can be accessed using the . operator
func main() {
	v:= Vertex{1, 2}
	fmt.Println(v.X)
	v.X = 3
	fmt.Println(v.X)
}
