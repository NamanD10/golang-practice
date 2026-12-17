package main


import (
	"fmt"
	"math"
)

//Just like for statement the if statement also does not require parantheses but braces are necessary
func sqrt(x float64) string {
	if x < 0 {
		return sqrt(-x) + "i"
	}
	return fmt.Sprint(math.Sqrt(x))
}

func main() {
	fmt.Println(sqrt(2), sqrt(-4))
}