package main

import (
	"fmt"
)

// Methods in Go
// A method is a function that is associated with a specific type.
// Methods allow you to define behavior for your types and can be used to manipulate the data within those types.
// Methods are defined using a special syntax that includes a receiver argument, which specifies the type the method is associated with.

// Defining a struct type
type Rectangle struct {
	Width  float64
	Height float64
}

// Method to calculate the area of the rectangle
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Method to calculate the perimeter of the rectangle
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Using a pointer receiver to modify the struct
func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

func main() {
	rect := Rectangle{Width: 10, Height: 5}
	fmt.Printf("Rectangle: %+v\n", rect)
	fmt.Printf("Area: %.2f\n", rect.Area())
	fmt.Printf("Perimeter: %.2f\n", rect.Perimeter())

	fmt.Println("===================================================")

	rect.Scale(4)
	fmt.Printf("Scaled Rectangle: %+v\n", rect)
	fmt.Printf("Scaled Area: %.2f\n", rect.Area())
	fmt.Printf("Scaled Perimeter: %.2f\n", rect.Perimeter())
}
