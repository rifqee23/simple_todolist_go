package test

import (
	"fmt"
	"github.com/rifqee23/simple_todolist_go/internal/handler"
	"github.com/rifqee23/simple_todolist_go/internal/service"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTodo(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	recorder := httptest.NewRecorder()

	todoService := service.NewTodoService()
	todoHandler := handler.NewTodoHandler(todoService)

	todoHandler.ListTodo(recorder, request)

	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)

	fmt.Println(string(body))
}

func TestPost(t *testing.T) {
	requestBody := strings.NewReader("title=Baring")
	request := httptest.NewRequest(http.MethodPost, "http://localhost:8080", requestBody)
	request.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	todoService := service.NewTodoService()
	todoHandler := handler.NewTodoHandler(todoService)

	todoHandler.AddTodo(recorder, request)

	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)

	fmt.Println(string(body))
}
