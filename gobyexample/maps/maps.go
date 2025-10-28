package main

import "fmt"

// Maps are Go’s built-in associative data type (sometimes called hashes or dicts in other languages).
// A map maps keys to values.
// The zero value of a map is nil.
// A nil map has no keys, nor can keys be added.
// To create a map, use the builtin make=> make(map[key-type]val-type)

func main() {
	m := make(map[string]int)
	m["k1"] = 7
	m["k2"] = 13

	fmt.Println("map:", m)

	v1 := m["k1"]
	fmt.Println("v1:", v1)

	fmt.Println("len of m:", len(m))

	delete(m, "k2")
	fmt.Println("updated map:", m)

	_, prs := m["k2"]
	fmt.Println("k2 present:", prs)

	_, prs1 := m["k1"]
	fmt.Println("k1 present:", prs1)

	clear(m)
	fmt.Println("map:", m)

	n := map[string]int{"foo": 1, "bar": 2}
	fmt.Println("map:", n)

	for k, v := range n {
		fmt.Println(k, v)
	}

	for k := range n {
		fmt.Println("key:", k)
	}
}
