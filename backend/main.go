package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"

	"github.com/gorilla/mux"
)

type Todo struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

type TodoStore struct {
	todos  []Todo
	nextID int
	mutex  sync.RWMutex
}

func NewTodoStore() *TodoStore {
	return &TodoStore{
		todos:  make([]Todo, 0),
		nextID: 1,
	}
}

func (ts *TodoStore) GetTodos() []Todo {
	ts.mutex.RLock()
	defer ts.mutex.RUnlock()
	
	result := make([]Todo, len(ts.todos))
	copy(result, ts.todos)
	return result
}

func (ts *TodoStore) AddTodo(text string) Todo {
	ts.mutex.Lock()
	defer ts.mutex.Unlock()
	
	todo := Todo{
		ID:   ts.nextID,
		Text: text,
	}
	ts.todos = append(ts.todos, todo)
	ts.nextID++
	return todo
}

func (ts *TodoStore) DeleteTodo(id int) bool {
	ts.mutex.Lock()
	defer ts.mutex.Unlock()
	
	for i, todo := range ts.todos {
		if todo.ID == id {
			ts.todos = append(ts.todos[:i], ts.todos[i+1:]...)
			return true
		}
	}
	return false
}

type Server struct {
	store *TodoStore
}

func NewServer() *Server {
	return &Server{
		store: NewTodoStore(),
	}
}

func (s *Server) enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func (s *Server) handleOptions(w http.ResponseWriter, r *http.Request) {
	s.enableCORS(w)
	w.WriteHeader(http.StatusOK)
}

func (s *Server) getTodos(w http.ResponseWriter, r *http.Request) {
	s.enableCORS(w)
	w.Header().Set("Content-Type", "application/json")
	
	todos := s.store.GetTodos()
	json.NewEncoder(w).Encode(todos)
}

func (s *Server) createTodo(w http.ResponseWriter, r *http.Request) {
	s.enableCORS(w)
	w.Header().Set("Content-Type", "application/json")
	
	var req struct {
		Text string `json:"text"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	
	if req.Text == "" {
		http.Error(w, "Text is required", http.StatusBadRequest)
		return
	}
	
	todo := s.store.AddTodo(req.Text)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(todo)
}

func (s *Server) deleteTodo(w http.ResponseWriter, r *http.Request) {
	s.enableCORS(w)
	
	vars := mux.Vars(r)
	idStr := vars["id"]
	
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	
	if !s.store.DeleteTodo(id) {
		http.Error(w, "Todo not found", http.StatusNotFound)
		return
	}
	
	w.WriteHeader(http.StatusNoContent)
}

func main() {
	server := NewServer()
	
	r := mux.NewRouter()
	
	r.HandleFunc("/todos", server.handleOptions).Methods("OPTIONS")
	r.HandleFunc("/todos/{id}", server.handleOptions).Methods("OPTIONS")
	
	r.HandleFunc("/todos", server.getTodos).Methods("GET")
	r.HandleFunc("/todos", server.createTodo).Methods("POST")
	r.HandleFunc("/todos/{id}", server.deleteTodo).Methods("DELETE")
	
	fmt.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
