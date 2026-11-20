package internal

type Task struct {
	Id    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type TaskStorage struct {
	tasks []Task
}

func NewTaskStorage() *TaskStorage {
	return &TaskStorage{tasks: []Task{
		{Id: 1, Title: "Milk", Done: true},
		{Id: 2, Title: "Shashlik", Done: false},
		{Id: 3, Title: "Bulochka", Done: false},
	}}
}

func (s *TaskStorage) GetAll() []Task {
	return s.tasks
}
