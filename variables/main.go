package main

import "fmt"

func main() {
	// var name = "John"
	var age int
	var name string
	var active bool

	const AppName = "Expense Manager"

	// This line will cause a compile-time error because constants cannot be reassigned.
	// AppName = "Expense Tracker"

	fmt.Println(name)
	fmt.Println(age)
	fmt.Println(active)

	// var a int32 = 10
	// var b int64 = 20

	// fmt.Println(a + b)
}
