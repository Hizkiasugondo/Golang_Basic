package main

import "fmt"

type BlackList func(string) bool

func registration(name string, blackList BlackList) {
	if blackList(name) {
		fmt.Println("You are Blocked", name)
	} else {
		fmt.Println("welcome", name)
	}
}
func main() {
	blacklist := func(name string) bool {
		return name == "anjing"
	}
	registration("Hizkia", blacklist)

	registration("anjing", func(name string) bool {
		return name == "anjing"
	})

}
