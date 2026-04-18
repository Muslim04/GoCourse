package main

import "fmt"

func Slices() {
	var s []int
	t := []int{}
	u := make([]int, 5)
	v := make([]int, 0, 5)
	fmt.Printf("%d, %d, %T, %5t, %#[3]v\n", len(s), cap(s), s, s == nil)
	fmt.Printf("%d, %d, %T, %5t, %#[3]v\n", len(t), cap(t), t, t == nil)
	fmt.Printf("%d, %d, %T, %5t, %#[3]v\n", len(u), cap(u), u, u == nil)
	fmt.Printf("%d, %d, %T, %5t, %#[3]v\n", len(v), cap(v), v, v == nil)
	// Output
	// 0, 0, []int, true, []int(nil)
	// 0, 0, []int, false, []int{}
	// 5, 5, []int, false, []int{0, 0, 0, 0, 0}
	// 0, 5, []int, false, []int{}

	// 	Go 1.2 added the “three index” slice operator [i:j:k] where
	// length is j-i and capacity is k-i

	a := []int{1, 2, 3}
	b := a[0:1]
	c := b[0:2]

	b = append(b, 4)
	fmt.Printf("a[%p] = %v\n", &a, a) // a[0xc000014020] = [1 4 3]
	fmt.Printf("b[%p] = %[1]v\n", b)

	c = append(c, 5)
	fmt.Printf("a[%p] = %v\n", &a, a) // a[0xc000014020] = [1 4 5]
	fmt.Printf("c[%p] = %[1]v\n", c)  // c[0xc000014020] = [1 4 5]

	c = append(c, 6)                  // forces allocation!
	fmt.Printf("a[%p] = %v\n", &a, a) // a[0xc000014020] = [1 4 5]
	fmt.Printf("c[%p] = %[1]v\n", c)  // c[0xc000078030] = [1 4 5 6]

	c[0] = 9                          // mutates a different array!
	fmt.Printf("a[%p] = %v\n", &a, a) // a[0xc000014020] = [1 4 5]
	fmt.Printf("c[%p] = %[1]v\n", c)  // c[0xc000078030] = [9 4 5 6]

}
