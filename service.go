package main

import (
	"errors"
	"strings"
)

type TaskService interface {
	CreateTask(task *Task) error
	GetAllTasks() ([]Task, error)
	GetTaskByID(id int) (*Task, error)
	UpdateTask(task *Task) error
	DeleteTask(id int) error
}

type TaskServiceImpl struct {
	repo TaskRepository
}

func NewTaskService(repo TaskRepository) TaskService {
	return &TaskServiceImpl{repo: repo}
}

// Вспомогательная функция (доступна только в этом файле)
func validateTask(task *Task) error {
	task.Title = strings.TrimSpace(task.Title)
	if task.Title == "" {
		return errors.New("Название задачи не может быть пустым")
	}
	return nil
}

func (s *TaskServiceImpl) CreateTask(task *Task) error {
	if err := validateTask(task); err != nil {
		return err
	}
	return s.repo.Create(task)
}

func (s *TaskServiceImpl) GetAllTasks() ([]Task, error) {
	tasks, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func (s *TaskServiceImpl) GetTaskByID(id int) (*Task, error) {
	task, err := s.repo.GetByID(id)

	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrTaskNotFound
	}
	return task, nil
}

func (s *TaskServiceImpl) UpdateTask(task *Task) error {
	if err := validateTask(task); err != nil {
		return err
	}
	return s.repo.Update(task)
}

func (s *TaskServiceImpl) DeleteTask(id int) error {
	err := s.repo.Delete(id)
	if err != nil {
		return err
	}
	return nil
}
