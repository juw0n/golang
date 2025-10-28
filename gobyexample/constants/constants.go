package main

import (
	"fmt"
	"math"
)

const s string = "Hello, Go World!"

func main() {
	fmt.Println(s)

	const n = 500000000
	const d = 3e20 / n
	fmt.Println(d)

	fmt.Println(int64(d))

	fmt.Println(math.Sin(n))

	const f = 3e20 / n
	fmt.Println(f)
	fmt.Println(float64(f))
	fmt.Println(uint64(f))
}
