package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

var todos Todos
var storage = NewStorage[Todos]("testserver/todos.json")

func main() {
	storage.Load((&todos))

	http.HandleFunc("/todos", todosHandler)
	http.HandleFunc("/toggle", toggleHandler)
	http.HandleFunc("/delete", deleteHandler)

	fmt.Println(("Server running on :8080"))

	http.ListenAndServe(":8080", nil)
}

func todosHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		json.NewEncoder(w).Encode(todos)
		return
	}

	if r.Method == http.MethodPost {
		var body struct {
			Title string `json:"title"`
		}

		err := json.NewDecoder(r.Body).Decode(&body)

		if err != nil {
			http.Error(w, "Invalid request", 400)
			return
		}

		todos.add(body.Title)
		storage.Save(todos)

		json.NewEncoder(w).Encode(todos)
	}
}

func toggleHandler(w http.ResponseWriter, r *http.Request) {

	var body struct {
		Index int `json:"index"`
	}

	err := json.NewDecoder(r.Body).Decode(&body)

	if err != nil {
		http.Error(w, "Invlid request", 400)
		return
	}

	todos.toggle(body.Index)
	storage.Save(todos)

	json.NewEncoder(w).Encode(todos)
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {

	var body struct {
		Index int `json:"index"`
	}

	err := json.NewDecoder(r.Body).Decode(&body)

	if err != nil {
		http.Error(w, "Invalid request", 400)
		return
	}

	todos.delete(body.Index)
	storage.Save(todos)

	json.NewEncoder(w).Encode(todos)
}
