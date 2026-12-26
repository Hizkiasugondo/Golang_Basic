package main

import "fmt"

func main() {
	var a = 10
	var b = 3
	var c = a + b
	var d = c * b
	fmt.Println("Total a + b = ", c)
	fmt.Println("Total b + c = ", d)

	var i = 10
	i += 10
	fmt.Println(i)

	i += 5
	fmt.Println(i)

	var j = 1
	j++ //j = j + 1
	fmt.Println(j)
}
