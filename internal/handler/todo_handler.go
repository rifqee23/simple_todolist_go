package handler

import (
	"github.com/rifqee23/simple_todolist_go/internal/service"
	"github.com/rifqee23/simple_todolist_go/web"
	"net/http"
	"strconv"
)

type TodoHandler struct {
	service *service.TodoService
}

func NewTodoHandler(svc *service.TodoService) *TodoHandler {
	return &TodoHandler{
		service: svc,
	}
}

func (t *TodoHandler) ListTodo(writer http.ResponseWriter, request *http.Request) {
	todos := t.service.GetAll()
	err := web.Templates.ExecuteTemplate(writer, "list", todos)
	if err != nil {
		return
	}
}

func (t *TodoHandler) AddTodo(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Redirect(writer, request, "/", http.StatusSeeOther)
		return
	}
	title := request.FormValue("title")

	if title == "" {
		http.Error(writer, "Title Wajib di isi", http.StatusBadRequest)
	}
	t.service.InsertTodo(title)
	http.Redirect(writer, request, "/", http.StatusSeeOther)

}

func (t *TodoHandler) UpdateTodo(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Redirect(writer, request, "/", http.StatusMethodNotAllowed)
		return
	}
	idStr := request.FormValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(writer, "Invalid ID", http.StatusBadRequest)
		return
	}

	t.service.CompleteTodo(id)

	http.Redirect(writer, request, "/", http.StatusSeeOther)

}

func (t *TodoHandler) DeleteTodo(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Redirect(writer, request, "/", http.StatusMethodNotAllowed)
		return
	}

	idStr := request.FormValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(writer, "Invalid ID", http.StatusBadRequest)
		return
	}

	t.service.DeleteTodo(id)

	http.Redirect(writer, request, "/", http.StatusSeeOther)
}
