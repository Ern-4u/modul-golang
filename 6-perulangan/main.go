package main

import "fmt"

func main() {
	for i := 0; i < 5; i++ {
		fmt.Println("perulangan ke", i)
	}

	//penggunaan for dengan kondisi
	var i = 0
	for i < 5 {
		fmt.Println("perulangan ke", i)
		i++
	}

	//penggunaam for tanpa kondisi
	for {
		fmt.Println("perulangan ke", i)
		i++
		if i == 10 {
			break
		}
	}

	//penggunaan for dengan range
	var xs = "123"

	for i, v := range xs {
		fmt.Println("index", i, "=", string(v))
	}

	//looping aray dan tanda _
	var ys = [5]int{10, 20, 30, 40, 50}
	for _, v := range ys {
		fmt.Println("Value=", v)
	}

	var zs = ys[0:2] // mengambil index 0 sampai sebelum index 2 (yaitu index 0 dan 1)
	for _, v := range zs {
		fmt.Println("Value=", v)
	}

	//looping map (pasangan key dan value)
	var kvs = map[byte]int{'a': 0, 'b': 1, 'c': 2}
	for k, v := range kvs {
		fmt.Println("Key=", k, "Value=", v)
	}

	for range kvs {
    	fmt.Println("Done")
	}

	for i := range 5 {
		fmt.Print(i)
	}

	//penggunaan break dan continue
	for i := 1; i <= 10; i++ {
		if i%2 == 1 {
			continue
		}

		if i > 8 {
			break
		}

		fmt.Println("Angka", i)
	}

	//pemanfaataan label pada perulangan bersarang
	outerLoop:
	for i := 0; i < 5; i++ {
		for j := 0; j < 5; j++ {
			if i == 3 {
				break outerLoop
			}
			fmt.Print("matriks [", i, "][", j, "]", "\n")
		}
	}

	

}