package main

import "fmt"

func Strings() {

	// byte: a synonym for uint8
	// rune: a synonym for int32 for characters
	// string: an immutable sequence of “characters”
	// physically a sequence of bytes (UTF-8 encoding)
	// logically a sequence of (unicode) runes

	s := "élite"
	fmt.Printf("%8T %[1]v\n", s)
	fmt.Printf("%8T %[1]v\n", []rune(s))
	fmt.Printf("%8T %[1]v\n", []byte(s))

}
