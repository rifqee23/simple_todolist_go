package service

import "github.com/rifqee23/simple_todolist_go/internal/model"

type TodoService struct {
	todos  []model.Todo
	nextID int
}

func NewTodoService() *TodoService {
	return &TodoService{
		todos: []model.Todo{
			{ID: 1, Title: "Belajar", Complete: false},
		},
		nextID: 2,
	}
}

func (t *TodoService) GetAll() []model.Todo {
	return t.todos
}

func (t *TodoService) InsertTodo(title string) model.Todo {
	todos := model.Todo{ID: t.nextID, Title: title, Complete: false}
	t.todos = append(t.todos, todos)
	t.nextID++
	return todos
}

func (t *TodoService) CompleteTodo(id int) bool {
	for i := range t.todos {
		if t.todos[i].ID == id {
			t.todos[i].Complete = true
			return true
		}
	}
	return false
}

func (t *TodoService) DeleteTodo(id int) bool {
	for i := range t.todos {
		if t.todos[i].ID == id {
			t.todos = append(t.todos[:i], t.todos[i+1:]...)
			return true
		}
	}
	return false
}
