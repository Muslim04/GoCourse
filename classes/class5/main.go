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
	//"sort"
)

func main() {

	scan := bufio.NewScanner(os.Stdin)
	words := make(map[string]int)

	scan.Split(bufio.ScanWords)

	for scan.Scan() {
		words[scan.Text()]++
	}

	fmt.Println(len(words), "unique words")
}

// maps
