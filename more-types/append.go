package main

import "fmt"

//Go provides a built in function append to append new elements to a slice, 
//The first parameter s of append is a slice of type T, and the rest are T values to append to the slice.
//The resulting value of append is a slice containing all the elements of the original slice plus the provided values.

func main() {
	var s []int
	printSlice(s)

	// append works on nil slices.
	s = append(s, 0)
	printSlice(s)

	// The slice grows as needed.
	s = append(s, 1)
	printSlice(s)

	// We can add more than one element at a time.
	s = append(s, 2, 3, 4)
	printSlice(s)

	s = append(s, 5)
	printSlice(s)
}

func printSlice(s []int) {
	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)
}