package main 

import "fmt"

func main() {
	i, j := 42, 2701 

	p := &i         // point to i
	fmt.Println(*p) // to read i through the pointer
	*p = 21         // *p means the value at address p 
	fmt.Println(i)  // the new value of i

	p = &j         // point to j
	*p = *p / 37   // divide j through the pointer
	fmt.Println(j) // see the new value of j

}