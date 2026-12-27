package main

import "fmt"

func main() {
	names := [...]string{"Hizkia", "Imanuel", "Sugondo", "Dinul", "Hayat", "nandika", "Rafli"}

	slice1 := names[2:4]
	fmt.Println(slice1)

	slice2 := names[5:7]
	fmt.Println(slice2)

	slice3 := names[3:]
	fmt.Println(slice3)

	slice4 := names[:]
	fmt.Println(slice4)

	days := [...]string{"senin", "selas", "rabu", "kamis", "jumat", "sabtu", "minggu"}

	dayslice1 := days[5:]
	fmt.Println(dayslice1)

	dayslice1[0] = "sabtu baru"
	dayslice1[1] = "minggu baru"
	fmt.Println(dayslice1)
	fmt.Println(days)

	dayslice2 := append(dayslice1, "Libur Baru")
	dayslice2[0] = "minggu lama"
	fmt.Println(dayslice2)
	fmt.Println(days)

	var newslice []string = make([]string, 2, 5)
	newslice[0] = "Hizkia"
	newslice[1] = "sugondo"

	fmt.Println(newslice)
	fmt.Println(len(newslice))
	fmt.Println(cap(newslice))

	newSlice2 := append(newslice, "Imauel")
	fmt.Println(newSlice2)
	fmt.Println(len(newSlice2))
	fmt.Println(cap(newSlice2))

	newSlice2[0] = "Dinul"
	fmt.Println(newSlice2)
	fmt.Println(newslice)

	fromSlice := days[:]
	toSlice := make([]string, len(fromSlice), cap(fromSlice))

	copy(toSlice, fromSlice)

	fmt.Println(fromSlice)
	fmt.Println(toSlice)
}
