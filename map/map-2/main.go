package main

import "fmt"

func main() {
	// Membuat map kosong. Map siap digunakan untuk menyimpan pasangan key-value.
	mapKosong := make(map[string]int)
	fmt.Println("Map kosong:", mapKosong)

	// Membuat map sekaligus mengisi data awal.
	mahasiswa := map[string]int{
		"triady": 90,
		"velik":  100,
		"fajar":  80,
	}
	fmt.Println("Data awal:", mahasiswa)

	// Menambah key baru. Jika key sudah ada, nilainya akan diperbarui.
	mahasiswa["sinta"] = 95
	mahasiswa["triady"] = 98
	fmt.Println("Setelah tambah/update:", mahasiswa)

	// Mengambil value berdasarkan key.
	fmt.Println("Nilai triady:", mahasiswa["triady"])

	// Gunakan value, ok untuk membedakan key yang tidak ada dari value 0.
	nilai, ada := mahasiswa["velik"]
	fmt.Println("Nilai velik:", nilai, "| key ada:", ada)
	_, ada = mahasiswa["budi"]
	fmt.Println("Key budi ada:", ada)

	// Menghapus pasangan key-value berdasarkan key.
	delete(mahasiswa, "fajar")
	fmt.Println("Setelah hapus fajar:", mahasiswa)

	// len menghitung jumlah pasangan key-value di map.
	fmt.Println("Panjang map:", len(mahasiswa))
}
