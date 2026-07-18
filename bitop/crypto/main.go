package main

import "fmt"

func main() {
	key := []byte("secret key")
	message := []byte("hello world")

	encryptedMsg := xorCrypt(key, message)
	fmt.Printf("Encrypted message: %v\n", encryptedMsg) // Prints [27 0 15 30 10 84 87 4 23 21 23]
	fmt.Printf("Decrypted message: %s", xorCrypt(key, encryptedMsg)) // Prints hello world
	// bitwise left/right 
	fmt.Println(2 << 1)  // Prints 4. 2 * 2^1 = 4
	fmt.Println(2 << 2)  // Prints 8. 2 * 2^2 = 8	

}

func xorCrypt(key, message []byte) []byte {
	for i, char := range message {
		message[i] = key[i%len(key)] ^ char
	}
	return message
}
