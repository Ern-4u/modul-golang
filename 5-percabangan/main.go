package main

import "fmt"

func main() {

	var point = 8

	if point == 10 {
		fmt.Println("lulus dengan nilai sempurna")
	} else if point > 5 {
		fmt.Println("lulus")
	} else if point == 4 {
		fmt.Println("hampir lulus")
	} else {
		fmt.Printf("tidak lulus. nilai anda %d\n", point)
	}

	// kondisi switch case
	nilai := 8
	switch nilai {
	case 10:
		fmt.Println("lulus dengan nilai sempurna")
	case 9, 8, 7, 6:
		fmt.Println("lulus")
	case 5:
		fmt.Println("hampir lulus")
	default:
		fmt.Printf("tidak lulus. nilai anda %d\n", nilai)
	}
}