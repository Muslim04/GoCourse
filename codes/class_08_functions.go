package main

import (
	"fmt"
	// "os"
)

func Do() error {
	const a = 21

	type b struct {
		val int
	}

	var c int
	reallyDoIt := func() { // only anonymous funcs with assignment
		fmt.Println(c)
	}
	fmt.Println(reallyDoIt)

	return nil
}
func Functions() {
	// Functions are "first class" objects;

	// we can:
	// define them - even inside another function
	// create anonymous function literals
	// pass them as function paramaters / return values
	// store them in variables
	// store them in slices and maps(but not as keys)
	// send and receive them in channels
	// write methods against a function type
	// compare a function var against nil

	// methods cannot be defined in a function(only at package scope)
	// The "signature" of a function = "order & type" of its parameters and return values

	// PASSING BY VALUE OR REFERNCE
	// By value:
	// numbers, bools
	// arrays, structs

	// by reference:
	// things passed by pointer(&x)
	// strings (but they're immutable)
	// slices
	// maps
	// channels

	// Functions can have multiple return values
	// every return statement must have all values specified

	// DEFER
	// The defer statement captures a function call to run at function exit
	// the scope of a defer statement is the defer function

	//f := os.Stdin

	// if len(os.Args) > 1 {
	// 	if f, err := os.Open(os.Args[1]); err != nil {
	// 		fmt.Fprint(os.Stderr, err)
	// 	}
	// 	defer f.Close()

	// }
}
