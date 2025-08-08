package main

import (
	"fmt"
	"maps"
)

func main() {
	var a [5]int
	b := make(map[string]int)
	b["a"] = 1
	b["b"] = 2
	c := []int{1, 2, 3}
	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(c)
}
