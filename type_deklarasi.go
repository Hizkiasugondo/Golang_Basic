package main

import "fmt"

func main() {
	type NoKTP string

	var ktpKia NoKTP = "11111111"

	var contoh string = "22222222"
	var contohktp NoKTP = NoKTP(contoh)

	fmt.Println(ktpKia)
	fmt.Println(contohktp)

}
