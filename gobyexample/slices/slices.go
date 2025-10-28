package main

import (
	"fmt"
	"slices"
)

// A slices are typed only by the elements they contain (not the number of elements).
// An uninitialized slice equals to nil and has length 0.
// To create a slice with non-zero length, use the builtin make.

func main() {
	var s []string
	fmt.Println("uninit:", s, s == nil, len(s) == 0)

	s = make([]string, 3)
	fmt.Println("slices contents:", s, "slices len:", len(s), " slices capacity:", cap(s))

	s[0] = "a"
	s[1] = "b"
	s[2] = "c"
	fmt.Println("set:", s)

	s = append(s, "d")
	s = append(s, "e", "f")
	fmt.Println("appended:", s)
	fmt.Println("slices len:", len(s), " slices capacity:", cap(s))

	c := make([]string, len(s))
	copy(c, s)
	fmt.Println("copied slices:", c)

	l := s[2:5]
	fmt.Println("slices l[2:5]:", l)

	l = s[:5]
	fmt.Println("slices l[:5]:", l)

	l = s[2:]
	fmt.Println("slices l[2:]:", l)

	t := []string{"g", "h", "i"}
	fmt.Println("dcl:", t)

	t2 := []string{"j", "k", "l", "m", "n", "o", "p", "q"}
	if slices.Equal(t, t2) {
		fmt.Println("t and t2 are equal")
	} else {
		fmt.Println("t and t2 are not equal")
	}
	fmt.Println("t2 capacity:", cap(t2), " t2 length:", len(t2))

	twoD := make([][]int, 5)
	for i := range 5 {
		innerLen := i + 1
		twoD[i] = make([]int, innerLen)
		for j := range twoD[i] {
			twoD[i][j] = i + j
		}
	}
	fmt.Println("2d: ", twoD)
}
