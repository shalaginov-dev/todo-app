package repository

import (
	"errors"
	"slices"
	"sync"
	"todo-app/internal/domain"
)

type TaskStorage struct {
	mu    sync.Mutex
	tasks []domain.Task
}

var ErrTaskNotFound = errors.New("task not found")

func NewTaskStorage() *TaskStorage {
	return &TaskStorage{tasks: []domain.Task{
		{Id: 1, Title: "Milk", Done: true},
		{Id: 2, Title: "Shashlik", Done: false},
		{Id: 3, Title: "Bulochka", Done: false},
	}}
}

func (s *TaskStorage) GetAll() []domain.Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	tasksCopy := make([]domain.Task, len(s.tasks))
	copy(tasksCopy, s.tasks)
	return tasksCopy
}

func (s *TaskStorage) Create(title string) domain.Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	task := domain.Task{Id: len(s.tasks) + 1, Title: title, Done: false}
	s.tasks = append(s.tasks, task)
	return task
}

func (s *TaskStorage) GetTaskByID(id int) (domain.Task, error) {
	var task domain.Task
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := slices.IndexFunc(s.tasks, func(s domain.Task) bool {
		return s.Id == id
	})
	if idx == -1 {
		return task, ErrTaskNotFound

	}
	task = s.tasks[idx]
	return task, nil
}
