package main

import (
	"fmt"
	"strconv"
)

func main() {
	var text string = "123"
	number, err := strconv.Atoi(text) //Konversi string ke int menggunakan strconv.Atoi()
	if err != nil {
		fmt.Println("Error konversi:", err)
		return
	}else {
		fmt.Println("String:", text)
		fmt.Println("Number (int):", number)
	}
}