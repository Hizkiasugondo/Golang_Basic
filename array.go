package main

import "fmt"

func main() {
	var names [3]string

	names[0] = "Hizkia"
	names[1] = "Imanuel"
	names[2] = "Sugondo"

	fmt.Println(names[2])

	names[1] = "Noni"
	fmt.Println(names[1])

	var values = [3]int{
		90,
		70,
		85,
	}
	fmt.Println(values)

	var nilai = [...]int{
		90,
		70,
		85,
		109,
		70,
	}
	fmt.Println(nilai)
	fmt.Println(len(nilai))

}
