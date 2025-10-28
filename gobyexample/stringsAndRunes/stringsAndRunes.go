package main

import (
	"fmt"
	"unicode/utf8"
)

// Strings and Runes in Go
// A string is a sequence of bytes, and a rune is a Unicode code point.
// Strings are immutable in Go, meaning once created, their content cannot be changed.
// To modify a string, you need to convert it to a slice of runes or bytes, make the changes, and then convert it back to a string.
// The built-in package "unicode/utf8" provides functions to work with UTF-8 encoded strings.

func main() {
	s := "Hello, 世界" // A string containing both ASCII and non-ASCII characters
	fmt.Println("String:", s)

	// Length of the string in bytes
	fmt.Println("Length in bytes:", len(s))

	// Counting runes (Unicode code points) in the string
	runeCount := utf8.RuneCountInString(s)
	fmt.Println("Number of runes:", runeCount)

	// Iterating over the string by bytes
	fmt.Println("Iterating by bytes:")
	for i := 0; i < len(s); i++ {
		fmt.Printf("Byte %d: %x\n", i, s[i])
	}
	fmt.Println("===================================================")

	// Iterating over the string by runes
	fmt.Println("Iterating by runes:")
	for i, r := range s {
		fmt.Printf("Rune %d: %c (code point: %x)\n", i, r, r)
	}
	fmt.Println("===================================================")

	// Converting string to a slice of runes
	runes := []rune(s)
	fmt.Println("Slice of runes:", runes)

	// Modifying a rune in the slice
	runes[7] = '界' // Changing '世' to '界'
	modifiedString := string(runes)
	fmt.Println("Modified string:", modifiedString)

	// Converting string to a slice of bytes
	bytes := []byte(s)
	fmt.Println("Slice of bytes:", bytes)

	// Modifying a byte in the slice
	bytes[0] = 'h' // Changing 'H' to 'h'
	modifiedByteString := string(bytes)
	fmt.Println("Modified byte string:", modifiedByteString)
	fmt.Println("===================================================")
}
