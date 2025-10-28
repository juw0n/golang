package main

import (
	"fmt"
)

func main() {
	// range over an array
	arr := [5]int{10, 20, 30, 40, 50}
	fmt.Println("Array:", arr)

	sum := 0
	for i, v := range arr {
		fmt.Printf("Index: %d, Value: %d\n", i, v)
		sum += v
	}
	fmt.Println("Sum of array elements:", sum)
	fmt.Println("===================================================")

	// range over a slice
	slice := []string{"Go", "is", "fun"}
	fmt.Println("Slice:", slice)

	for i, v := range slice {
		fmt.Printf("Index: %d, Value: %s\n", i, v)
	}
	fmt.Println("===================================================")

	// range over a map
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	fmt.Println("Map:", m)

	for k, v := range m {
		fmt.Printf("Key: %s, Value: %d\n", k, v)
	}
	fmt.Println("===================================================")

	// range over a string
	str := "hello"
	fmt.Println("String:", str)

	for i, v := range str {
		fmt.Printf("Index: %d, Rune: %c\n", i, v)
	}
	fmt.Println("===================================================")

	// range over channels
	ch := make(chan int, 5)
	for i := 1; i <= 5; i++ {
		ch <- i * 10
	}
	close(ch)

	fmt.Println("Channel values:")
	for v := range ch {
		fmt.Println(v)
	}
}
