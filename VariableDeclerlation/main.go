package main

import (
	"fmt"
)

func main() {

	x := 10.10
	fmt.Println(&x)

	ptr := &x
	fmt.Printf("Type: %T\nValue strored:%v\n", ptr, ptr)

	fmt.Println("Address of ptr:", &ptr)
	fmt.Println(*ptr)

}
