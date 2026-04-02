// basic types

package main

import (
	"fmt"
)

func main() {
	var a int
	a = 5
	var f = 2.01

	fmt.Printf("Hello, World! %v", a)
	fmt.Printf("%8T, %[1]v", f)
}
