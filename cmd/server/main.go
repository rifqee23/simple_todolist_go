package main

import (
	"github.com/rifqee23/simple_todolist_go/internal/handler"
	"github.com/rifqee23/simple_todolist_go/internal/service"
	"net/http"
)

func main() {
	todoService := service.NewTodoService()
	todoHandler := handler.NewTodoHandler(todoService)
	mux := http.NewServeMux()
	mux.HandleFunc("/", todoHandler.ListTodo)
	mux.HandleFunc("/add", todoHandler.AddTodo)
	mux.HandleFunc("/complete", todoHandler.UpdateTodo)
	mux.HandleFunc("/delete", todoHandler.DeleteTodo)

	server := http.Server{
		Addr:    "localhost:8080",
		Handler: mux,
	}
	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
