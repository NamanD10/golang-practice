package main 

import "fmt"

type Vertex struct {
	X int 
	Y int 
}
//Pointer can be assigned to a struct, to access its field value we can use (*p).X
//But since this is difficult to type golang allows us to use it like this also p.X
func main() {
	v := Vertex{1, 2}
	p := &v
	p.X = 1e9
	fmt.Println(v)	
}