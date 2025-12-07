package main

import (
	"fmt"
	"strings"
)

func main() {
	text := "Halo, Dunia !"

	// Mengubah menjadi huruf kecil
	fmt.Println("Lowercase : ", strings.ToLower(text))

	// Mengubah menjadi huruf besar
	fmt.Println("Uppercase : ", strings.ToUpper(text))

	// Mengecek apakah string dimulai dengan "Halo"
	fmt.Println("StartsWith Halo ? : ", strings.HasPrefix(text, "Halo"))

	// Mengecek apakah mengandung kata "Dunia"
	fmt.Println("Contains Dunia ? ", strings.Contains(text, "Dunia"))

	// Memisahkan string berdasarkan delimiter
	parts := strings.Split("Apel, Banana, Cerry", ",")
	fmt.Println("Split :", parts)

	// Mengganti bagian string
	newText := strings.ReplaceAll(text, "Dunia", "Golang")
	fmt.Println("Replace : ", newText)
}
