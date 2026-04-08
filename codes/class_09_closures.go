package main

import "fmt"

func do(d func()) {
	d()
}
func Closures() {
	fmt.Println("Hello Closures!")
	// scope is static, based on the code at compile time
	// lifetime depends on runtime

	// a Closure is when a function inside another function "closes over"
	// one or more local variables of the outer function
	// f := fib()

	// for x := f(); x < 100; x = f() {
	// 	fmt.Println(x)
	// }

	// the inner variables are unique to each closure

	// Closure gothca
	// !! avoid closing over a variable that is mutating(loop index)

	for i := 0; i < 4; i++ {

		v := func() {
			fmt.Printf("%d  @ %p\n", i, &i)
		}

		do(v)
	}

}

func fib() func() int {
	a, b := 0, 1

	return func() int {
		a, b = b, a+b
		return b
	}
}

// The inner function(anonymous) get a reference to the outer function's vars
// Those variables may end up with a much longer lifetime than expected - as long as
// there's a reference to the inner function
