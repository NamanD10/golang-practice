package main 

import "fmt"

//You can skip the index or value by assigning to _.
//if you only want index, you can omit the second variable
func main() {
	pow := make([]int , 10)
	
	for i:= range pow {
		pow[i] = 1 << uint(i) // == 2**i
	}

	for _, value := range pow { 
		fmt.Printf("%d\n", value)
	}
}