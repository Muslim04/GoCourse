package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("printing a line to standard output")
	fmt.Fprintln(os.Stderr, "printing to error output")
}
