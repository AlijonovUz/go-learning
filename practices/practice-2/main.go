package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	manager *TodoManager
	items   []Task
	cursor  int
	adding  bool
	input   string
}

func initialModel(m *TodoManager) model {
	return model{
		manager: m,
		items:   m.orderedTasks(false),
	}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	// Yangi vazifa yozish rejimi
	if m.adding {
		switch key.Type {
		case tea.KeyEsc:
			m.adding = false
			m.input = ""
		case tea.KeyEnter:
			title := strings.TrimSpace(m.input)
			if title != "" {
				m.manager.AddTask(title)
				m.items = m.manager.orderedTasks(false)
			}
			m.adding = false
			m.input = ""
		case tea.KeyBackspace:
			if len(m.input) > 0 {
				m.input = m.input[:len(m.input)-1]
			}
		case tea.KeyRunes:
			m.input += string(key.Runes)
		case tea.KeySpace:
			m.input += " "
		}
		return m, nil
	}

	// Ro'yxatda yurish rejimi
	switch key.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.items)-1 {
			m.cursor++
		}
	case "a":
		m.adding = true
		m.input = ""
	case "enter":
		if len(m.items) > 0 {
			_ = m.manager.CompleteTask(m.items[m.cursor].ID, true)
			m.items = m.manager.orderedTasks(false)
		}
	case "ctrl+z":
		if len(m.items) > 0 {
			_ = m.manager.CompleteTask(m.items[m.cursor].ID, false)
			m.items = m.manager.orderedTasks(false)
		}
	case "d":
		if len(m.items) > 0 {
			_ = m.manager.DeleteTask(m.items[m.cursor].ID)
			m.items = m.manager.orderedTasks(false)
			if m.cursor >= len(m.items) && m.cursor > 0 {
				m.cursor--
			}
		}
	}

	return m, nil
}

func (m model) View() string {
	var b strings.Builder
	b.WriteString("TODO — [↑/↓] yurish | [Enter] bajarildi | [a] qo'shish | [d] o'chirish | [q] chiqish\n\n")

	if len(m.items) == 0 {
		b.WriteString("  (Vazifalar ro'yxati bo'sh — 'a' bosib qo'shing)\n")
	} else {
		for i, t := range m.items {
			cursor := "  "
			if m.cursor == i {
				cursor = "> "
			}
			b.WriteString(cursor + formatTask(t) + "\n")
		}
	}

	if m.adding {
		b.WriteString(fmt.Sprintf("\nYangi vazifa: %s█  (Enter — saqlash, Esc — bekor qilish)\n", m.input))
	}

	return b.String()
}

func main() {
	todo := NewTodoManager()
	p := tea.NewProgram(initialModel(todo))
	if _, err := p.Run(); err != nil {
		fmt.Println("Xato:", err)
		os.Exit(1)
	}
}
