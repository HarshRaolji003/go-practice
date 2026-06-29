package main

import "fmt"

func getRole(role string) {
	switch role {
	case "admin":
		fmt.Println("You are an admin")
	case "user":
		fmt.Println("You are a user")
	default:
		fmt.Println("You are a guest")
	}
}

func main() {
	age := 18
	role := "admin"

	if age >= 18 {
		fmt.Println("Adult")
	} else {
		fmt.Println("Minor")
	}

	getRole(role)
}
