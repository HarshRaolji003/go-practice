package main

import "fmt"

type UserName struct {
    Name string
    Age  int
}

// value receiver (does not modify)
func (u UserName) Greet() {
    fmt.Println("Hello,", u.Name)
}

// pointer receiver (modifies original)
func (u *UserName) SetAge(age int) {
    u.Age = age
}

