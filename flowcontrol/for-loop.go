package main 

import "fmt"

func main() {
	sum := 0

	//There is only the "for" keyowrd for loops in go 
	//this is syntax for for loop and there is no parantheses for stating the condition of for loop like java or js 
	//the variable used in for's initialiser statement is only available to the for loop scope
 
	for i:=0; i<10; i++ {
		sum += i
	}
	fmt.Println(sum)

	//the initialiser and post statement are not necessary but the condition statement is 
	//but the semicolon is necessary
	sum = 1
	for ; sum < 1000; {
		sum += sum
	}
	fmt.Println(sum)
}