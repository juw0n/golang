package main

// Functions are defined with the func keyword.
// A function can take zero or more arguments.
// A function can return zero or more results.
// When a function has multiple return values, they are enclosed in parentheses.
import "fmt"

func add(x int, y int) int {
	return x + y
}

func swap(x, y string) (string, string) {
	return y, x
}

func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}

func clear(m map[string]int) {
	for k := range m {
		delete(m, k)
	}
}

// variadic functions
// A function can be variadic, meaning it can be called with any number of trailing arguments.
// The last parameter in the function signature is prefixed with ... (ellipsis).
// Inside the function, the type of the variadic parameter is a slice of the specified type.

func printAll(args ...int) {
	fmt.Print(args)

	total := 0
	for _, v := range args {
		total += v
	}
	fmt.Println(" total:", total)
}

// recursive functions
// A function may call itself. Such functions are known as recursive functions.
// Here is an example of a recursive function that computes the factorial of a number.

func factorial(n int) int {
	if n == 0 {
		return 1
	}
	return n * factorial(n-1)
}

func main() {
	fmt.Println("1 + 2 =", add(1, 2))
	a, b := swap("hello", "world")
	fmt.Println(a, b)
	c, d := split(17)
	fmt.Println("split 17:", c, d)
	fmt.Println("===================================================")

	m := map[string]int{"a": 1, "b": 2}
	fmt.Println("map before clear:", m)
	clear(m)
	fmt.Println("map after clear:", m)
	fmt.Println("===================================================")

	args := []int{1, 2, 3, 4}
	printAll(args...)
	printAll(1, 2)
	printAll(1, 2, 3, 4, 5)
	printAll()
	fmt.Println("===================================================")

	fmt.Println("factorial 5:", factorial(5))
	fmt.Println("factorial 10:", factorial(10))
	fmt.Println("===================================================")

	var fib func(n int) int
	fib = func(n int) int {
		if n < 4 {
			return n
		}
		return fib(n-1) + fib(n-2)
	}
	fmt.Println("fibonacci 7:", fib(7))
	fmt.Println("fibonacci 10:", fib(10))
}
