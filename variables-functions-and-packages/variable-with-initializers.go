package main 

import "fmt"

// initialisers used with var keyword can implicitly
var i, j = 1, 2

func main() {
	var c, python, java = true, false, "no!"
	fmt.Println(i, j, c, python, java) 
}