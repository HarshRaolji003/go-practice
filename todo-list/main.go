package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
)

func main() {
    http.HandleFunc("/todos", handleTodos)
    http.HandleFunc("/todos/", handleTodoByID)

    fmt.Println("Server running at http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}

// GET /todos and POST /todos
func handleTodos(w http.ResponseWriter, r *http.Request) {
    if r.Method == "GET" {
        respondJSON(w, GetTodos())
        return
    }

    if r.Method == "POST" {
        var body struct {
            Title string `json:"title"`
        }

        json.NewDecoder(r.Body).Decode(&body)
        todo := AddTodo(body.Title)
        respondJSON(w, todo)
        return
    }

    http.Error(w, "Method not allowed", 405)
}

// PUT /todos/:id and DELETE /todos/:id
func handleTodoByID(w http.ResponseWriter, r *http.Request) {
    idStr := r.URL.Path[len("/todos/"):]
    id, _ := strconv.Atoi(idStr)

    switch r.Method {

    case "PUT":
        var body struct {
            Done bool `json:"done"`
        }
        json.NewDecoder(r.Body).Decode(&body)

        err := UpdateTodo(id, body.Done)
        if err != nil {
            http.Error(w, err.Error(), 404)
            return
        }

        respondJSON(w, GetTodos())

    case "DELETE":
        err := DeleteTodo(id)
        if err != nil {
            http.Error(w, err.Error(), 404)
            return
        }

        respondJSON(w, GetTodos())

    default:
        http.Error(w, "Method not allowed", 405)
    }
}

func respondJSON(w http.ResponseWriter, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(data)
}
