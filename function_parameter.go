package main

import "fmt"

func aboutMe(myName string, myAge int) {
	fmt.Println("Nama Saya : ", myName, "Umur saya :", myAge)
}

func main() {
	aboutMe("Hizkia", 21)
	aboutMe("Dinul", 23)
}
