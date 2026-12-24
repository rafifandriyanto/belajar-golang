package main

import (
	"fmt"
	"strconv"
)

func main() {
	// Konversi boolean ke string menggunakan strconv.FormatBool()
	trueValue := true
	falseValue := false

	strTrue := strconv.FormatBool(trueValue)
	strFalse := strconv.FormatBool(falseValue)

	fmt.Println("Boolean ke string (true):", strTrue)
	fmt.Println("Boolean ke string (false):", strFalse)

	// Konversi string ke boolean menggunakan strconv.ParseBool()
	val, err := strconv.ParseBool(strFalse)
	if err != nil {
		fmt.Println("Error parsing:", err)
		return
	}
	fmt.Println("String ke boolean:", val)
}