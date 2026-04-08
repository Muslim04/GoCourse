package main

import (
	"fmt"
)

func Controls() {
	for i := 0; i < 10; i++ {
		fmt.Printf("(%d %d)\n", i, i*i)
	}
}
