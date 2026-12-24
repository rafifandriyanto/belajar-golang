package main

import "fmt"

func main() {
	var a int = 10
	var b float64 = float64(a) //Ubah dari int ke float64
	var c string = fmt.Sprintf("%d", a) //Ubah dari int ke string
	
	fmt.Println("Int:", a)
	fmt.Println("Float64:", b)
	fmt.Println("String:", c)
}