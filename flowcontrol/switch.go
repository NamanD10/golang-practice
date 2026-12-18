package main

import (
	"fmt"
	"runtime"
)

//Switch statement in go does not need parantheses for cases 
//Apart from that Go only runs the selected case not every other case as in the case of C, Java etc 
//The break statement needed at the end of every case block is provided automatically in Go 
//Go's switch cases does not need to be constants and also the values involved don't need to be integer always 
func main() {
	fmt.Print("Go runs on ")
	switch os := runtime.GOOS; os {
	case "darwin":
		fmt.Println("macOS.")
	case "linux":
		fmt.Println("Linux.")
	default:
		fmt.Printf("%s.\n", os)
	}
}