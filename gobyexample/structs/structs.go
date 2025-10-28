package main

import (
	"fmt"
)

// Structs in Go
// A struct is a composite data type that groups together variables under a single name.
// Each variable in a struct is called a field, and fields can be of different types.
// Structs are useful for organizing related data and creating complex data structures.
// Structs are mutable.

// Defining a struct type
type Person struct {
	Name   string
	Age    int
	Email  string
	Active bool
}

func newPerson(Name string) *Person {
	p := Person{Name: Name}
	p.Age = 42
	p.Email = "none"
	p.Active = true
	return &p
}

func main() {
	fmt.Println(Person{"Alice", 30, "alice.doe@gmail.com", true})
	fmt.Println(Person{Name: "Bob", Age: 25, Email: "bob.john@gmail.com"})
	fmt.Println(Person{Name: "Charlie", Age: 35})
	fmt.Println(&Person{Name: "Ann", Age: 40})

	fmt.Println(newPerson("Frank"))
	fmt.Println("===================================================")
	q := Person{Name: "Eve", Age: 28, Email: "eve.alone@gmail.com"}
	fmt.Println(q)
	fmt.Println(q.Name) // Accessing a field

	u := &q
	fmt.Println(u.Age) // Accessing a field through a struct pointer

	u.Age = 29 // Modifying a field
	fmt.Println(u.Age)
	fmt.Println(q.Age)

	fmt.Println("===================================================")

	// Anonymous struct
	v := struct {
		X int
		Y int
	}{X: 10, Y: 20}
	fmt.Println(v)
	fmt.Println(v.X)
	fmt.Println(v.Y)
	fmt.Println("===================================================")

	// Nested structs
	type Address struct {
		City    string
		Country string
	}

	type Employee struct {
		Person  // Embedding Person struct
		Address // Embedding Address struct
		Role    string
	}

	e := Employee{
		Person:  Person{Name: "David", Age: 32, Email: "david.lon@gmail.com"},
		Address: Address{City: "London", Country: "UK"},
		Role:    "Developer",
	}
	fmt.Println(e)
	fmt.Println(e.Name) // Accessing embedded struct field
	fmt.Println(e.City) // Accessing embedded struct field
	fmt.Println(e.Role) // Accessing Employee struct field
	fmt.Println("===================================================")

}
