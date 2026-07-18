package main 

import "fmt"

//Bit manipulation or bitwise operations refers to manipulating individual or groups of bits in a computer's memory using logical operations to solve a problem. CPUs supporting specialized bitwise instructions are designed to execute bit-level operations efficiently, including AND, OR, XOR, SHIFT, and other similar operations. As these instructions are implemented in hardware, they offer excellent performance and are widely used in high-performance computing applications.
func main() {
	a := 0b101010
	b := 0b010101
	c := 0b010011

	printBinary(a & c)    // Prints "10" (Binary AND operation)
	printBinary(a | b)    // Prints "111111" (Binary OR operation)
	printBinary(a ^ b)    // Prints "111111" (Binary XOR operation)
	printBinary(^c)       // Prints "-10100" (Binary Negation operation)
	printBinary(a << 2)   // Prints "10101000" (Binary Left Shift operation)
	printBinary(a >> 2)   // Prints "1010" (Binary Right Shift operation)
	printBinary(a ^ (^a)) // Prints "-1" (XOR with its own negation)
}

// printBinary prints an int as its binary string using strconv.FormatInt.
func printBinary(n int) {
	fmt.Println(strconv.FormatInt(int64(n), 2))
}
	
