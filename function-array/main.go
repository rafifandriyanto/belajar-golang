package main

import "fmt"

func main() {
	number := [10]int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}

	fmt.Println("Jumlah elemen array: ", len(number))
	fmt.Println("Isi array: ", number)
	fmt.Println("Isi array index ke-3: ", number[3])
	number[5] = 99
	fmt.Println("Isi array index ke-5 setelah diubah: ", number[5])

	fmt.Println("Ini adalah array :")
	
	for index, value := range number {
		fmt.Println("Index: ", index, " Value: ", value)
	}

	arr1 := [5]int{1, 2, 3, 4, 5}
	arr2 := [5]int{5, 6, 7, 8, 9}

	fmt.Println("arr1 == arr2:" ,arr1 == arr2)
	fmt.Println("arr1 != arr2:" ,arr1 != arr2)
}