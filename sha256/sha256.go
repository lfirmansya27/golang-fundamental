package main // Deklarasi package utama yang akan dieksekusi

import (
	"crypto/sha256" // Import package crypto/sha256 untuk hashing SHA-256
	"fmt"           // Import package fmt untuk formatting dan printing
)

func main() {
	s := "sha256 this string" // Deklarasi variabel s dengan string yang akan di-hash
	h := sha256.New()         // Membuat hasher SHA-256 baru
	h.Write([]byte(s))        // Menulis data string s (dikonversi ke byte) ke hasher

	bs := h.Sum(nil) // Menghitung hash SHA-256 final dan menyimpannya dalam variabel bs (byte slice)

	fmt.Println(s)         // Menampilkan string asli
	fmt.Printf("%x\n", bs) // Menampilkan hasil hash dalam format hexadecimal
}
