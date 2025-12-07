package main

import "fmt"

func main() {
	mahasiswa := map[string]string{
		"nama":  "Luthfi Firmansya",
		"kelas": "RPL",
	}

	fmt.Println("Nama :", mahasiswa["nama"])
	fmt.Println("Nama :", mahasiswa["kelas"])

	mahasiswa["jurusan"] = "Rekayasa Perangkat Lunak"
	fmt.Println("jurusan :", mahasiswa["jurusan"])
}
