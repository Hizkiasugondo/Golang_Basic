package main

import "fmt"

func main() {
	name := "Imanuellll"

	if name == "Hizkia" {
		fmt.Println("Hello Hizkia")
	} else if name == "Imanuel" {
		fmt.Println("Hello Imanuel")
	} else if name == "Sugondo" {
		fmt.Println("Hello Sugondo")
	} else {
		fmt.Println("Hi,Boleh Kenalan? ")
	}

	if length := len(name); length > 5 {
		fmt.Println("Nama terlalu Panjang")
	} else {
		fmt.Println("Nama sudah benar")
	}
}
