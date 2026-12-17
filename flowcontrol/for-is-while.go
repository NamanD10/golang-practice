//If we drop the semi colons from the last for loop used in previous file 
//It kinda becomes the while loop of Go

package main 

import "fmt"

func main() {
	sum := 1
	for sum < 1000 {
		sum += sum 
	}
	fmt.Println(sum)
}