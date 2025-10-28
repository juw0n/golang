package main

import "fmt"

func main() {
	fmt.Println("This for loops")

	i := 1
	for i <= 5 {
		fmt.Println(i)
		i = i + 1
	}

	for j := 5; j >= 1; j-- {
		fmt.Println(j)
	}

	for i := range 5 {
		fmt.Println("Range", i)
	}

	for {
		fmt.Println("Loop")
		break
	}

	for n := range 6 {
		if n%2 == 0 {
			continue
		}
		fmt.Println(n)
	}
}
