// Arrays
// arrays are typed by size, which is fixed at compile time
// array are passed by value, thus elements are copied

// Slices
// slices are by passed by reference, no copying

// slices are used more often as function params

// var w = [...]{1, 2, 3} // array
// var x = []{0, 0, 0} // slice
package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

func ComplexTypes() {

	s := string("string")
	fmt.Println(len(s), s)

	scan := bufio.NewScanner(os.Stdin)
	words := make(map[string]int)

	scan.Split(bufio.ScanWords)

	for scan.Scan() {
		words[scan.Text()]++
	}

	fmt.Println(len(words), "unique words")

	type kv struct {
		key string
		val int
	}

	var ss []kv

	for k, v := range words {
		ss = append(ss, kv{k, v})
	}

	sort.Slice(ss, func(i, j int) bool {
		return ss[i].val > ss[j].val
	})
	for _, s := range ss[:3] {
		fmt.Println(s.key, "appears", s.val, "times")
	}
}

// maps
// maps are passed by reference
// The type used for the key must have == and != defined(not slices, maps, functions)
