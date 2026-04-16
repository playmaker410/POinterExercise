package main

import "fmt"

func swap(x, y *float64) {
	temp := *x
	*x = *y
	*y = temp

}
func main() {

	x, y := 5.5, 8.8
	swap(&x, &y)
	fmt.Println(x, y)

}
