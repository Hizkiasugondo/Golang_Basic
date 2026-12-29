package main

import "fmt"

func logging() {
	fmt.Println("Berhasil Memanggil Function")
}

func runApplication() {
	defer logging()
	fmt.Println("Run Application")
}

func main() {
	runApplication()
}
