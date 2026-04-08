package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func cat() {
	for _, fname := range os.Args[1:] {
		file, err := os.Open(fname)

		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}

		if _, err := io.Copy(os.Stdout, file); err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}

		file.Close()

	}
}

func wc() {
	var total_lc, total_wc, total_cc int

	for _, fname := range os.Args[1:] {
		var lc, wc, cc int

		file, err := os.Open(fname)

		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}

		scan := bufio.NewScanner(file)

		for scan.Scan() {
			s := scan.Text()

			cc += len(s)
			wc += len(strings.Fields(s))
			lc++

		}
		total_lc += lc
		total_wc += wc
		total_cc += cc
		fmt.Printf("%7d %7d %7d %s\n", lc, wc, cc, fname)
		file.Close()
	}
	fmt.Printf("%7d %7d %7d total\n", total_lc, total_wc, total_cc)
}

func IO() {
	// for the I/O operations we use "fmt" package
	// cat()
	wc()

	a := 12
	b := 345
	c := 1.2
	d := 3.45

	fmt.Printf("%d %d\n", a, b)   // 12 345
	fmt.Printf("%#x %x\n", a, b)  // 0xc 159
	fmt.Printf("%f %.2f\n", c, d) // 1.200000 3.45

	fmt.Println()

	fmt.Printf("|%6d|%6d|\n", a, b)     // |    12|   345|
	fmt.Printf("|%06d|%06d|\n", a, b)   // |000012|000345|
	fmt.Printf("|%-6d|%-6d|\n", a, b)   // |12 |345 |
	fmt.Printf("|%6.2f|%6.2f|\n", c, d) // | 1.20| 3.45|

	s := []int{1, 2, 3}
	e := [3]rune{'a', 'b', 'c'}
	m := map[string]int{"and": 1, "or": 2}

	fmt.Printf("%T\n", s)  // []int
	fmt.Printf("%v\n", s)  // [1, 2, 3]
	fmt.Printf("%#v\n", s) // []int[1, 2, 3]

	fmt.Printf("%T\n", e)  // [3]int32
	fmt.Printf("%q\n", e)  // ['a' 'b' 'c']
	fmt.Printf("%v\n", e)  // [97 98 99]
	fmt.Printf("%#v\n", e) // [3]int32{97, 98, 99}

	fmt.Printf("%T\n", m)  // map[string]int
	fmt.Printf("%v\n", m)  // map[and:1 or:2]
	fmt.Printf("%#v\n", m) // map[string]int{"and":1, "or":2} 6

	// package "os" has functions to OPEN, CREATE and List Directories

	// package "io" has functions to READ and WRITE, "bufio" provides the buffered I/O scanners

	// 	Package io/ioutil has extra utilities such as reading an entire file
	// to memory, or writing it out all at once

	// Package strconv has utilities to convert to/from string representations

}
