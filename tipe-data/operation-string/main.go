package main

import (
	"fmt"
	"strings"
)

func main() {
	text := "Hello, World!"

	//Mengubah menjadi huruf kecil
	lowerText := strings.ToLower(text)
	
	//Mengubah menjadi huruf besar
	upperText := strings.ToUpper(text)

	//Mengecek apakah string dimulai dengan "Hello"
	startsWithHello := strings.HasPrefix(text, "Hello")

	//Mengecek apakah string diakhiri dengan "World!"
	endsWithWorld := strings.HasSuffix(text, "World!")

	//Memisahkan string berdasarkan delimiter ", "
	parts := strings.Split("Lemon, Orange, Apple", ", ")
	splitText := strings.Split(text, ", ")

	//Mengganti bagian string "World" dengan "Golang"
	replacedText := strings.Replace(text, "World", "Golang", 1)

	//menampilkan hasil string
	fmt.Println("Original Text: ", text)
	fmt.Println("Lowercase: ", lowerText)
	fmt.Println("Uppercase: ", upperText)
	fmt.Println("Starts with 'Hello': ", startsWithHello)
	fmt.Println("Ends with 'World!': ", endsWithWorld)
	fmt.Println("Split Parts: ", parts)
	fmt.Println("Split Text: ", splitText)
	fmt.Println("Replaced Text: ", replacedText)
}





