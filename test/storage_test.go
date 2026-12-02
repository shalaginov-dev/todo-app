package test

import (
	"sync"
	"testing"
	"todo-app/internal/repository"
)

func TestCreateConcurrent(t *testing.T) {
	storage := repository.NewTaskStorage()
	wg := sync.WaitGroup{}

	wg.Add(100)
	for range 100 {
		go func() {
			defer wg.Done()
			storage.Create("title")
		}()
	}
	wg.Wait()
	tasks := storage.GetAll()
	if len(tasks) != 103 {
		t.Fatalf("tasks: %d required: %d", len(tasks), 103)
	}
	for i := 0; i < 103; i++ {
		if tasks[i].Id != i+1 {
			t.Errorf("task id: %d id required: %d", tasks[i].Id, i+1)
		}
	}
}
