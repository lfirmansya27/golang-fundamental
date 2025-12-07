package main

import "fmt"

func main() {
	a := 10
	b := 3

	fmt.Println("a + b = ", a+b)
	fmt.Println("a - b = ", a-b)
	fmt.Println("a * b = ", a*b)
	fmt.Println("a / b = ", a/b)
	fmt.Println("a % b = ", a%b)

	x := 7.0
	y := 2.0
	fmt.Println("x / y = ", x/y)

	x += 2
	fmt.Println("x += 2 :", x)

	x -= 4
	fmt.Println("x -= 4", x)
}
