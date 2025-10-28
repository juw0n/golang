package main

import "fmt"

// Pointers in Go
// A pointer is an object holds the memory address of a value.
// The type of a pointer is written as *T, where T is the type of the value the pointer points to.
// The zero value of a pointer is nil.
// The & operator generates a pointer to its operand.
// The * operator denotes the pointer's underlying value.
// A pointer references a location in memory, and obtaining the value stored at that location is known as dereferencing the pointer

func zeroval(ival int) {
	ival = 0
}

func zeroptr(iptr *int) {
	*iptr = 0
}

func main() {
	var a int = 42
	var p *int = &a // point to a

	fmt.Println("Value of a:", a)
	fmt.Println("Address of a:", &a)
	fmt.Println("Value of p (address of a):", p)
	fmt.Println("Value pointed to by p (dereferencing p):", *p)

	*p = 21 // change the value at the address pointed to by p
	fmt.Println("New value of a after changing value via p:", a)
	fmt.Println("===================================================")
	var b int = 100
	p = &b // point to b now
	fmt.Println("Value of b:", b)
	fmt.Println("Address of b:", &b)
	fmt.Println("Value of p (address of b):", p)
	fmt.Println("Value pointed to by p (dereferencing p):", *p)

	*p = 50 // change the value at the address pointed to by p
	fmt.Println("New value of b after changing value via p:", b)
	fmt.Println("===================================================")
	i := 10
	fmt.Println("Initial value of i:", i)

	zeroval(i)
	fmt.Println("Value of i after zeroval (no change):", i)

	zeroptr(&i)
	fmt.Println("Value of i after zeroptr (changed):", i)

	fmt.Println("pointer:", &i) // pointer to i
	fmt.Println("value:", i)    // value of i
}
