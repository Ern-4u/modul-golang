package main

import "fmt"

func main() {
	var names [4]string
	names[0] = "trafalgar"
	names[1] = "d"
	names[2] = "water"
	names[3] = "law"

	fmt.Println(names[0], names[1], names[2], names[3])

	var fruits = [4]string{"apple", "grape", "banana", "melon"}

	fmt.Println("Jumlah element \t\t", len(fruits))
	fmt.Println("Isi semua element \t", fruits)

	// inisialisasi array tanpa jumlah element
	var numbers = [...]int{2, 3, 4, 5, 6}
	fmt.Println("Jumlah element \t\t", len(numbers))
	fmt.Println("Isi semua element \t", numbers)

	var fruits2 = [4]string{"apple", "grape", "banana", "melon"}

	for i := 0; i < len(fruits); i++ {
		fmt.Printf("elemen %d : %s\n", i, fruits2[i])
	}

	var fruits3 = [4]string{"apple", "grape", "banana", "melon"}

	for i, fruit3 := range fruits3 {
		fmt.Printf("elemen %d : %s\n", i, fruit3)
	}

	//Penggunaan Variabel Underscore _ Dalam for - range
	var fruits4 = [4]string{"apple", "grape", "banana", "melon"}

	for _, fruit4 := range fruits4 {
		fmt.Printf("nama buah : %s\n", fruit4)
	}

	
}
