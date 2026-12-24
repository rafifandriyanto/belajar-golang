package main

import "fmt"

func main() {
	mahasiswa := map[string]string{
		"nama":    "Velik",
		"jurusan": "Teknik Informatika",
		"angkatan": "2021",
	}
	fmt.Println("Nama mahasiswa:", mahasiswa["nama"])
	fmt.Println("Jurusan:", mahasiswa["jurusan"])
	fmt.Println("Angkatan:", mahasiswa["angkatan"])
}