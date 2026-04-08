package main

import (
	"fmt"
	// "hello"
	"os"
)

func intro() {

	// fmt.Println(hello.Say(os.Args[1:]))
	// a := 2
	// b := 2.1

	// fmt.Printf("%8T, value: %[1]v", a)
	// fmt.Printf("%16T, value: %[1]v", b)

	var sum float64
	var n int

	for {
		var val float64

		_, err := fmt.Fscanln(os.Stdin, &val)
		if err != nil {
			break
		}
		sum += val
		n++

	}
	if n == 0 {
		fmt.Fprintln(os.Stderr, "no values")
		os.Exit(-1)
	}

	fmt.Println("The average is", sum/float64(n))

}
