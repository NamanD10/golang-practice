package main

import "fmt"

//We can leave any of the high or low bound position while declaring a slice to get the default value
//Default for low bound is zero and high bound is the length of the array

func main() {
	s := []int{2, 3, 5, 7, 11, 13}

	fmt.Println(s[1:4])

	fmt.Println(s[:2])

	fmt.Println(s[1:])

	fmt.Println(s[:])
}