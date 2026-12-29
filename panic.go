package main

import "fmt"

func endAPP() {
	fmt.Println("End APP")
	message := recover()
	fmt.Println("Terjadi Panic", message)
}

func runApp(error bool) {
	defer endAPP()
	if error {
		panic("Ups Error")
	}
}

func main() {
	runApp(true)
}
