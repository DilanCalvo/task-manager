package store

import (
	"fmt"
	"sync"
	"task-manager/models"
	"time"
)

type TaskStore struct {
	mu sync.Mutex
	tasks map[int]models.Task
	nextId int

}

func NewTaskStore() *TaskStore {
	return &TaskStore{tasks: make(map[int]models.Task), nextId: 1}
}

func (s *TaskStore) Create(title, description string) models.Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	ID := s.nextId
	s.nextId++


	task := models.Task{
		ID: ID,
		Title: title,
		Description: description,
		Done: false,
		CreatedAt: time.Now(),

	}

	s.tasks[ID] = task
	return task
}

func (s *TaskStore) GetAll() []models.Task {

	s.mu.Lock()
	defer s.mu.Unlock()
	result := []models.Task{}
	for _, task := range s.tasks{ result = append(result, task) }
	return result
}

func (s *TaskStore) GetById(id int) (models.Task, bool){
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[id]
	return task, exists
}

func (s *TaskStore) Update(id int, title, description string, done bool) (models.Task, error){

	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[id]


	if exists {
		task.Title = title
		task.Description = description
		task.Done = done
		s.tasks[id] = task

		return task, nil

	} else {
		return models.Task{}, fmt.Errorf("task with id %d not found", id)
	}

}

func (s *TaskStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.tasks[id]

	if !exists{ return false }

	delete(s.tasks, id)
	return true
}