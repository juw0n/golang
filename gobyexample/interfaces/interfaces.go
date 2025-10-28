package main

import (
	"fmt"
	"math"
)

// Interfaces in Go
// Interfaces are named collections of method signatures.
// A type implements an interface by implementing its methods.
// Interfaces allow you to define behavior that can be shared across different types, enabling polymorphism.
// Interfaces are satisfied implicitly, meaning that a type does not need to explicitly declare that it implements an interface.

// Defining an interface
type Geometry interface {
	Area() float64
	Perimeter() float64
}

// Defining a struct type that implements the geometry interface
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}
func (s Square) Perimeter() float64 {
	return 4 * s.Side
}

// Function that takes a Geometry interface as an argument
func printGeometry(g Geometry) {
	fmt.Printf("Geometry: %+v\n", g)
	fmt.Printf("Area: %.2f\n", g.Area())
	fmt.Printf("Perimeter: %.2f\n", g.Perimeter())
}

func main() {
	c := Circle{Radius: 5}
	s := Square{Side: 4}

	fmt.Println("Circle:")
	printGeometry(c)

	fmt.Println("===================================================")

	fmt.Println("Square:")
	printGeometry(s)
}
