package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

type TaskHandler struct {
	service TaskService
}

func NewTaskHandler(service TaskService) *TaskHandler {
	return &TaskHandler{service: service}
}

// вспомогательная функция
func extractTaskID(r *http.Request) (int, error) {
	path := r.URL.Path

	idStr := strings.TrimPrefix(path, "/tasks/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	//проверяем метод
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}
	//читаем JSON из Body
	var task Task
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		http.Error(w, "Неверный JSON", http.StatusBadRequest)
		return
	}
	//вызываем Service
	err = h.service.CreateTask(&task)
	if err != nil {
		//Если Service вернул ошибку
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	//если все нормально, отдаем 201 created
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}

func (h *TaskHandler) GetAllTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Разрешен только метод GET", http.StatusMethodNotAllowed) //405 Status
		return
	}
	tasks, err := h.service.GetAllTasks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(tasks)
}

func (h *TaskHandler) GetTaskByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Разрешен только метод GET", http.StatusMethodNotAllowed)
		return
	}
	id, err := extractTaskID(r)
	if err != nil {
		http.Error(w, "Неверный ID задачи", http.StatusBadRequest)
		return
	}

	task, err := h.service.GetTaskByID(id)
	if err != nil {

		if errors.Is(err, ErrTaskNotFound) {
			http.Error(w, "Задача не найдена", http.StatusNotFound)
			return
		}

		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}

func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Разрешен только метод PUT", http.StatusMethodNotAllowed)
		return
	}
	id, err := extractTaskID(r)
	if err != nil {
		http.Error(w, "Неверный ID задачи", http.StatusBadRequest)
		return
	}
	var task Task
	err = json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		http.Error(w, "Неверный JSON", http.StatusBadRequest)
		return
	}
	task.ID = id

	err = h.service.UpdateTask(&task)
	if err != nil {

		if errors.Is(err, ErrTaskNotFound) {
			http.Error(w, "Задача не найдена", http.StatusNotFound)
			return
		}
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Разрешен только метод DELETE", http.StatusMethodNotAllowed)
		return
	}
	id, err := extractTaskID(r)
	if err != nil {
		http.Error(w, "Неверный ID задачи", http.StatusBadRequest)
		return
	}
	err = h.service.DeleteTask(id)
	if err != nil {

		if errors.Is(err, ErrTaskNotFound) {
			http.Error(w, "Задача не найдена", http.StatusNotFound)
			return
		}

		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Задача успешно удалена"})
}
