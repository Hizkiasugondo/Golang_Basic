package main

import "fmt"

type Customer struct {
	Name, Address string
	Age           int
}

func (customer Customer) sayHello(name string) {
	fmt.Println("Hello", name, "My Name is", customer.Name)
}

func main() {
	var hizkia Customer
	fmt.Println(hizkia)

	hizkia.Name = "Hizkia Sugondo"
	hizkia.Address = "Jogja"
	hizkia.Age = 21

	fmt.Println(hizkia)

	Nuel := Customer{
		Name:    "Nuel",
		Address: "Jogja",
		Age:     20,
	}
	fmt.Println(Nuel)

	Kia := Customer{"kia", "Jogja", 26}
	fmt.Println(Kia)

	Nuel.sayHello("Hizkia")
}
