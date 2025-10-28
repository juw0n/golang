package main

import (
	"fmt"
)

// Enums in Go
// Go does not have a built-in enum type like some other languages.
// Instead, you can use a combination of constants and iota to create enumerated types.
// Enums in Go are typically defined using a custom type and a set of constants.

// Defining a custom type for the enum
type Day int

// Defining constants using iota
const (
	Sunday Day = iota
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
)

// String method to get the string representation of the enum values
func (d Day) String() string {
	return [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}[d]
}

func main() {
	// Using the enum values
	var today Day = Wednesday
	fmt.Printf("Today is: %s\n", today)

	// Looping through all enum values
	fmt.Println("Days of the week:")
	for d := Sunday; d <= Saturday; d++ {
		fmt.Println(d)
	}
}
