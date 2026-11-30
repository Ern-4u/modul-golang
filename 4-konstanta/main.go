package main

import "fmt"

func main() {
	const firstName string = "Muhammad"
	const lastName = "Fauzan"

	fmt.Println(firstName)
	fmt.Println(lastName)
	fmt.Printf("Nama saya adalah %s %s\n", firstName, lastName)

	//deklarasi multi konstanta
	const (
		age = 19
		height = 170
	)

	fmt.Println(age)
	fmt.Println(height)
	fmt.Printf("Umur saya %d dan tinggi saya %d\n", age, height)

	// deklarasi konstanta dengan satu baris
	const umur, tinggi = 19, 170

	fmt.Println(umur)
	fmt.Println(tinggi)
	fmt.Printf("Umur saya %d dan tinggi saya %d\n", umur, tinggi)
	
}