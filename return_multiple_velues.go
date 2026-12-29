package main

import "fmt"

func getFullName() (string, string) {
	return "Hizkia", "Imanuel"
}

// func main() {
// 	firstName, middleName := getFullName()
// 	fmt.Println(firstName, middleName)
// }

func main() {
	firstName, _ := getFullName()
	fmt.Println(firstName)
}
