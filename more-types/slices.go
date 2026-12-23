//An array has a fixed size. A slice, on the other hand, is a dynamically-sized, flexible view into the elements of an array. 
//In practice, slices are much more common than arrays.

package main

import "fmt"

func main() {
	primes := [6]int{2, 3, 5, 7, 11, 13}
	
	//A slice is formed by specifying two indices, a low and high bound, separated by a colon:
	var s []int = primes[1:4]
	//The following expression creates a slice which includes elements 1 through 3 of a
	fmt.Println(s)
}