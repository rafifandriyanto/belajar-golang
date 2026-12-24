package main

import "fmt"

func main() {
	arr := [5]int{1, 2, 3, 4, 5}

	s1 := arr[:] //ini adalah untuk mengambil seluruh elemen array
	s2 := arr[1:4] //ini adalah untuk mengambil elemen array dari index ke-1 sampai index ke-3
	s3 := arr[2:] //ini adalah untuk mengambil elemen array dari index ke-2 sampai index terakhir
	s4 := arr[:3] //ini adalah untuk mengambil elemen array dari index ke-0 sampai index ke-2
	
	fmt.Println("s1:", s1)
	fmt.Println("s2:", s2)
	fmt.Println("s3:", s3)
	fmt.Println("s4:", s4)
}