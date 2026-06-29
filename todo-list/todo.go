package main

import (
	"errors"
)

type Todo struct{
	ID int `json:"id"`
	Title string `json:"title"`
	Done bool `json:"done"`
}

var todos []Todo
var nextID int = 1

func AddTodo(title string) Todo {
    todo := Todo{
        ID:    nextID,
        Title: title,
        Done:  false,
    }
    nextID++
    todos = append(todos, todo)
    return todo
}

func GetTodos() []Todo {
    return todos
}

func UpdateTodo(id int, done bool) error {
    for i := range todos {
        if todos[i].ID == id {
            todos[i].Done = done
            return nil
        }
    }
    return errors.New("todo not found")
}

func DeleteTodo(id int) error {
    for i := range todos {
        if todos[i].ID == id {
            todos = append(todos[:i], todos[i+1:]...)
            return nil
        }
    }
    return errors.New("todo not found")
}