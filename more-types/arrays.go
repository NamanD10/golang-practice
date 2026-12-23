package main 

import "fmt" 

func main() {
	var a [2]string //declares a variable a which is an array of size 2 and data type string
	a[0] = "Hello" //This is how we can access the members of an array
	a[1] = "World" 
	fmt.Println(a[0] , a[1])
	fmt.Println(a)

	primes := [6]int{2, 3, 5, 7, 11, 13} //Declaring and instantializing an array
	fmt.Println(primes)
}

//An array's length is part of its type, so arrays cannot be resized. This seems limiting, but don't worry; Go provides a 
//convenient way of working with arrays.