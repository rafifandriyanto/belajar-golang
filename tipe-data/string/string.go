package main

import "fmt"

func main() {
	//Deklarasi string dengan kutip ganda
	var name string = "Sueb"
	//Deklarasi string dengan kutip tunggal
	var city string = `Jakarta`
	//Deklarasi string dengan backtick (raw string literal)
	country := "Indonesia"
	
	//menampilkan hasil string
	fmt.Println("Name: ", name)
	fmt.Println("City: ", city)
	fmt.Println("Country: ", country)
}
