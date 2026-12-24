package main

import (
	"fmt"
)

func main() {
	//signed integers
	var i8 int8 = 127
	var i16 int16 = 32767
	var i32 int32 = 2147483647
	var i64 int64 = 9223372036854775807
	var i int = -100

	//unsigned integers
	var ui8 uint8 = 255
	var ui16 uint16 = 65535
	var ui32 uint32 = 4294967295
	var ui64 uint64 = 18446744073709551615
	var ui uint = 100

	//menampilkan hasil
	fmt.Println("Signed Integers:")
	fmt.Printf("int8: %d\n", i8)
	fmt.Printf("int16: %d\n", i16)
	fmt.Printf("int32: %d\n", i32)
	fmt.Printf("int64: %d\n", i64)
	fmt.Printf("int: %d\n", i)

	fmt.Println("\nUnsigned Integers:")
	fmt.Printf("uint8: %d\n", ui8)
	fmt.Printf("uint16: %d\n", ui16)
	fmt.Printf("uint32: %d\n", ui32)
	fmt.Printf("uint64: %d\n", ui64)
	fmt.Printf("uint: %d\n", ui)
}