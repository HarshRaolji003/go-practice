package main

import (
	"fmt"

	"rsc.io/quote"
)


func add(a int, b int) int{
    return a + b
}

// type User struct{
//     name string
//     role string
// }

// func user(){
//     user := User{
//         name: "John Doe",
//         role: "Admin",
//     }
//     // fmt.Println("User Map:", user)
//     fmt.Println(user.name);
// }

// func (u User) Greet() {
//     fmt.Println("Hello, my name is", u.name)
// }


func main() {
    var name string = "Practice Go"
    title:= "Learning Go"
    fmt.Println(title)
    fmt.Println(name)
    // Call add functino
    sum := add(5,7)
    fmt.Println("Sum", sum)
    // Dynamic array
    languages := []string{"Go", "Python"}
    languages = append(languages, "Typescript")

    fmt.Println("Languages:", languages)

    // Call customMap function
    // user()

    // user := User{name: "Harsh"}
    // user.Greet()

    // Pointer receiver example
    // u := UserName{Name: "Harsh", Age: 21}

    // u.Greet()

    // u.SetAge(22)
    // fmt.Println("Updated Age:", u.Age)

        fmt.Println(quote.Glass())

}
