package main

import (
	"fmt"
	"strconv"
)

func main() {
	var score int = 100
	//Konversi int ke string menggunakan strconv.Itoa()
	var scoreStr1 string = strconv.Itoa(score)
	//Konversi int ke string menggunakan fmt.Sprintf()
	var scoreStr string = fmt.Sprintf("%d", score)

	fmt.Println("Score (int):", score)
	fmt.Println("Score (string):", scoreStr1)
	fmt.Println("Score (string):", scoreStr)
}