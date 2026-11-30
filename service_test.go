package main

import (
	"errors"
	"testing"
)

type MockRepo struct {
	GetByIDResult *Task
	GetByIDError  error
}

func (m *MockRepo) Create(task *Task) error {
	return nil
}
func (m *MockRepo) GetAll() ([]Task, error) {
	return nil, nil
}
func (m *MockRepo) Update(task *Task) error {
	return nil
}
func (m *MockRepo) Delete(id int) error {
	return nil
}

func (m *MockRepo) GetByID(id int) (*Task, error) {
	return m.GetByIDResult, m.GetByIDError
}

// Test 1
func TestCreateTask_EmptyTitle(t *testing.T) {
	//create mock and service
	mockRepository := &MockRepo{}
	service := NewTaskService(mockRepository)

	emptyTask := &Task{Title: "    "}

	err := service.CreateTask(emptyTask)

	if err == nil {
		t.Errorf("Ожидали валидацию, но получили nil")
	}
}

func TestGetTaskByID_NotFound(t *testing.T) {
	mockRepository := &MockRepo{
		GetByIDResult: nil,
		GetByIDError:  nil,
	}
	service := NewTaskService(mockRepository)

	_, err := service.GetTaskByID(999)

	if !errors.Is(err, ErrTaskNotFound) {
		t.Errorf("Ожидали ErrTaskNotFound, но получили %v", err)
	}
}
