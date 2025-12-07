package main

import "fmt"

func main() {
	// Deklarasi int
	var i8 int8 = 127
	var i16 int16 = 32767
	var i32 int32 = 2147483647
	var i64 int64 = 9223372036854775807
	var i int = -100

	// Deklarasi uint
	var u8 uint8 = 255
	var u16 uint16 = 65535
	var u32 uint32 = 4294967295
	var u64 uint64 = 18446744073709551615
	var u uint = 100

	// Deklarasi nilai float
	var f32 float32 = 33.1415926535
	var f64 float64 = 3.14159265358979323846

	//Deklarasi variable boolean
	var isRaining bool = true
	var isSunny bool = false
	isLoggedIn := true
	hasPermission := false

	fmt.Println("Signed Integers : ")
	fmt.Printf("int8 : %v\n", i8)
	fmt.Printf("int16 : %v\n", i16)
	fmt.Printf("int32 : %v\n", i32)
	fmt.Printf("int64 : %v\n", i64)
	fmt.Printf("int : %v\n", i)

	fmt.Println("\nUnsigned Integers : ")
	fmt.Printf("uint8 : %v\n", u8)
	fmt.Printf("uint16 : %v\n", u16)
	fmt.Printf("uint32 : %v\n", u32)
	fmt.Printf("uint64 : %v\n", u64)
	fmt.Printf("uint : %v\n", u)

	fmt.Println("Nilai float32 : ", f32)
	fmt.Println("Nilai float64 : ", f64)

	fmt.Println("Apakah Hujan ?", isRaining)
	fmt.Println("Apakah Hujan ?", isSunny)
	fmt.Println("Apakah Hujan ?", isLoggedIn)
	fmt.Println("Apakah Hujan ?", hasPermission)
}
