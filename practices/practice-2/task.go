package main

import (
	"fmt"
	"strings"
)

type Task struct {
	ID    int
	Title string
	Done  bool
}

func formatTask(task Task) string {
	status := "[ ]"

	if task.Done {
		status = "[x]"
	}

	return fmt.Sprintf("%s #%d - %s", status, task.ID, task.Title)
}

func renderTasks(tasks []Task) string {
	var result strings.Builder
	for _, task := range tasks {
		result.WriteString(formatTask(task))
		result.WriteByte('\n')
	}

	return result.String()
}
