package main

import "fmt"

func main() {
	var angka [3]int = [3]int{10, 20, 30}
	fmt.Println("Angka: ", angka)
	fmt.Println("Isi array index ke-1: ", angka[1])
	fmt.Println("Panjang array: ", len(angka))
	angka[2] = 40
	fmt.Println("Isi array index ke-2 setelah diubah: ", angka[2])
}