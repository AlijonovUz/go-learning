package main

import "strings"

func IsDone(done bool) func(Task) bool {
	return func(task Task) bool {
		return task.Done == done
	}
}

func Search(query string) func(Task) bool {
	q := strings.ToLower(query)

	return func(task Task) bool {
		title := strings.ToLower(task.Title)
		return strings.Contains(title, q)
	}
}

func (m *TodoManager) FilterTasks(predicate func(Task) bool) string {
	matched := make([]Task, 0, len(m.tasks))
	for _, task := range m.orderedTasks(false) {
		if predicate(task) {
			matched = append(matched, task)
		}
	}
	return renderTasks(matched)
}
