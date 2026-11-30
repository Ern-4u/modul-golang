package main

import "fmt"

func main() {
	var fristName string = "Isa"
	
	// tanpa var dan deklarasi ripedata
	lastName := "Irawanto"

	fmt.Printf("Hallo %s %s\n", fristName, lastName)
	fmt.Println("Hallo " + fristName + " " + lastName)


	//deklarasi multi variabel
	var first, second, third string = "Isa", "Irawanto", "Ganteng"
	fmt.Println(first, second, third)

	//variable underscore "_"

	_ = "ini tidak akan di tampilkan"
	_ = "ini juga tidak akan di tampilkan"

	name, _ := "Isa", "Irawanto"
	fmt.Println(name)

	//deklarasi variabel menggunakan keyword new
	
}
