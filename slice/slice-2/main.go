package main

import "fmt"

func main() {
	s := make([]int, 5, 10) //membuat slice dengan panjang 5 dan kapasitas 10
	fmt.Println(s)
	fmt.Println("Panjang slice:", len(s)) //menampilkan panjang slice
	fmt.Println("Kapasitas slice:", cap(s)) //menampilkan kapasitas slice

	s = append(s, 10, 20)
	fmt.Println("Setelah di append :", s)

	slice2 := make([]int, 3)
	fmt.Println("Slice 2:", slice2)

	slice3 := copy(slice2, s)
	fmt.Println("Slice 3:", slice2)
	fmt.Println("Jumlah elemen yang di copy:", slice3)

	angka := []int{1, 2, 3, 4, 5}
	slice4 := angka[1:4]
	fmt.Println("Slice 4:", slice4)

}