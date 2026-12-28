package main

import "fmt"

func getHello(name string) string {
	hello := "Hello " + name
	return hello
}

func main() {
	result := getHello("KIA")
	fmt.Println(result)

	fmt.Println(getHello("KOI"))
	fmt.Println(getHello("KIO"))
}
