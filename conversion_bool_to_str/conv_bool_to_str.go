package main

import (
	"fmt"
	"strconv"
)

func main() {
	truth := true
	str := strconv.FormatBool(truth)
	fmt.Println("Boolean ke String : ", str)

	val, _ := strconv.ParseBool("true")
	fmt.Println("String ke Boolean : ", val)
}
