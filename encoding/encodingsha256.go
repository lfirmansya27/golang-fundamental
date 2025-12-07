package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func main() {

	data := "1"

	hasher := sha256.New()

	hasher.Write([]byte(data))

	hashedBytes := hasher.Sum(nil)

	hexHash := hex.EncodeToString(hashedBytes)

	fmt.Printf("Original Data : %s\n", data)
	fmt.Printf("SHA256 Hash : %s\n", hexHash)
}
