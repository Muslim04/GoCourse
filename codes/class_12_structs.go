package main

import (
	"fmt"
	"time"
)

// aggregate of similar types: slices and arrays
// struct is an aggregate of possibly different types
type Employee struct {
	Name   string
	Number int
	Boss   *Employee
	Hired  time.Time
}

func Structs() {

	employees := make(map[string]*Employee)

	var muslim = Employee{
		Name:   "Muslim",
		Number: 04,
		Boss:   employees["Maverick"],
		Hired:  time.Now(),
	}

	employees[muslim.Name] = &muslim

	fmt.Println((*employees["Muslim"]).Name)

	// anonymous structs are possible
	var album = struct {
		title  string
		artist string
		year   int
		copies int
	}{
		"The White Album",
		"The Beatles",
		1968,
		100000,
	}
	fmt.Printf("%T value: %[1]v\n", album)
	// initialization can be done without names
	//  by setting all fields in the correct order

}
