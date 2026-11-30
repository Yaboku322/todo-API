package main

import (
	"database/sql"
)

type TaskRepository interface {
	Create(task *Task) error
	GetAll() ([]Task, error)
	GetByID(id int) (*Task, error)
	Update(task *Task) error
	Delete(id int) error
}

type SQLiteTaskRepository struct {
	db *sql.DB
}

func (r *SQLiteTaskRepository) Create(t *Task) error {
	_, err := r.db.Exec("INSERT INTO tasks (title, done) VALUES (?, ?)", t.Title, t.Done)

	if err != nil {
		return err
	}
	return nil
}

func (r *SQLiteTaskRepository) GetAll() ([]Task, error) {
	rows, err := r.db.Query("SELECT id, title, done FROM tasks")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := []Task{}

	for rows.Next() {

		var t Task

		err := rows.Scan(&t.ID, &t.Title, &t.Done)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *SQLiteTaskRepository) GetByID(id int) (*Task, error) {

	var t Task

	row := r.db.QueryRow("SELECT id, title, done FROM tasks WHERE id = ?", id)

	err := row.Scan(&t.ID, &t.Title, &t.Done)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *SQLiteTaskRepository) Update(task *Task) error {

	result, err := r.db.Exec("UPDATE tasks SET title = ?, done = ? WHERE id = ?", task.Title, task.Done, task.ID)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrTaskNotFound
	}
	return nil
}

func (r *SQLiteTaskRepository) Delete(id int) error {

	result, err := r.db.Exec("DELETE FROM tasks WHERE id = ?", id)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrTaskNotFound
	}
	return nil
}
