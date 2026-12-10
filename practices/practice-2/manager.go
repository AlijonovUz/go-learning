package main

import (
	"fmt"
	"sort"
)

type TodoManager struct {
	tasks  map[int]Task
	nextID int
	count  int
}

func NewTodoManager() *TodoManager {
	return &TodoManager{
		tasks:  make(map[int]Task),
		nextID: 1,
	}
}

func (m *TodoManager) AddTask(title string) int {
	id := m.nextID
	m.tasks[id] = Task{
		ID:    id,
		Title: title,
	}
	m.nextID++
	m.count++

	return id
}

func (m *TodoManager) GetTask(id int) {
	task, exists := m.tasks[id]

	if !exists {
		fmt.Printf("#%d raqamli vazifa topilmadi.", id)
		return
	}

	fmt.Println(formatTask(task))
}

func (m *TodoManager) CompleteTask(id int, done bool) error {
	task, exists := m.tasks[id]
	if !exists {
		return fmt.Errorf("#%d raqamli vazifa topilmadi.", id)
	}

	task.Done = done
	m.tasks[id] = task
	return nil
}

func (m *TodoManager) CompleteMany(ids ...int) []error {
	var errs []error
	for _, id := range ids {
		if err := m.CompleteTask(id, true); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

func (m *TodoManager) DeleteTask(id int) error {
	_, exists := m.tasks[id]

	if !exists {
		return fmt.Errorf("#%d raqamli vazifa topilmadi.", id)
	}

	delete(m.tasks, id)
	m.count--

	return nil
}

func (m *TodoManager) orderedTasks(desc bool) []Task {
	tasks := make([]Task, 0, len(m.tasks))
	for _, task := range m.tasks {
		tasks = append(tasks, task)
	}

	sort.Slice(tasks, func(i, j int) bool {
		if desc {
			return tasks[i].ID > tasks[j].ID
		}
		return tasks[i].ID < tasks[j].ID
	})

	return tasks
}

func (m *TodoManager) ListTasks() {
	if m.count == 0 {
		fmt.Println("Vazifalar ro'yxati bo'sh")
		return
	}

	fmt.Printf("%s\n\nJami vazifalar soni: %d ta\n", renderTasks(m.orderedTasks(false)), m.count)
}
