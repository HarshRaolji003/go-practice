package main

import (
	"fmt"

	"example.com/greetings"
)

func add(a int, b int) int {
	return a + b
}

func substract(a int, b int) int {
	return a - b
}

func multiply(a int, b int) int {
	return a * b
}

func divide(a int, b int) float64 {
	return float64(a) / float64(b)
}

func main() {
	// var a int
	// var b int
	// var operation string

	// fmt.Print("Enter a and b numbers:")
	// fmt.Scan(&a, &b)

	// fmt.Println("What operation want to perform:")
	// fmt.Scan(&operation)

	// switch operation {
	// case "add":
	// 	result := add(a, b)
	// 	fmt.Println("The addition will be:", result)
	// case "substract":
	// 	result := substract(a, b)
	// 	fmt.Println("The substraction will be:", result)
	// case "multiply":
	// 	result := multiply(a, b)
	// 	fmt.Println("The multiplication will be:", result)
	// case "divide":
	// 	result := divide(a, b)
	// 	fmt.Println("The division will be:", result)

	// default:
	// 	fmt.Println("Invalid operation")
	// }

	a := [5]int{1, 2, 3, 4, 5}
	fmt.Println(a)

	b := [2]string{"Hello", "World"}
	fmt.Println(b)

	nums := [...]int{1, 2}
	fmt.Println("nums:", nums, "length:", len(nums))

	fmt.Println(nums[0])
	// nums[2] = 100
	// fmt.Println(nums[2])

	for i := 0; i < len(nums); i++ {
		fmt.Println("index:", i, "value:", nums[i])
	}

	// for index, value := range nums {
	// 	fmt.Println("index", index, "value:", value)
	// }

	matrix := [2][3]int{
		{1, 2, 3},
		{4, 5, 6},
	}
	fmt.Println(matrix[1][2])

	// Get a greeting message and print it.
	message := greetings.Hello("Gladys")
	fmt.Println(message)

}
