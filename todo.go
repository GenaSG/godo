package main

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aquasecurity/table"
)

type Todo struct {
	Title       string
	Completed   bool
	CreatedAt   time.Time
	CompletedAt *time.Time
}

type Todos []Todo

func (todos *Todos) add(title string) {
	tasks := strings.Split(title, "\n")
	//Reverting order to have list of subtasks
	for i, j := 0, len(tasks)-1; i < j; i, j = i+1, j-1 {
		tasks[i], tasks[j] = tasks[j], tasks[i]
	}
	todo := Todo{}
	for _, task := range tasks {
		todo = Todo{
			Title:       task,
			Completed:   false,
			CreatedAt:   time.Now(),
			CompletedAt: nil,
		}
		*todos = append(*todos, todo)
	}
	todos.sortByCompletion()
}

func (todos *Todos) sortByCompletion() {
	sort.Slice(*todos, func(i, j int) bool {
		jCompleted := (*todos)[j].Completed
		iCompleted := (*todos)[i].Completed
		if jCompleted && !iCompleted {
			return true
		}

		jDateCreated := (*todos)[j].CreatedAt
		iDateCreated := (*todos)[i].CreatedAt
		if jCompleted == iCompleted && !jCompleted && iDateCreated.After(jDateCreated) {
			return true
		}

		iDateCompleted := *(*todos)[i].CompletedAt
		jDateCompleted := *(*todos)[j].CompletedAt
		if jCompleted == iCompleted && jCompleted && iDateCompleted.After(jDateCompleted) {
			return true
		}

		return false
	})

}

func (todos *Todos) validateIndex(index int) error {
	if index < 0 || index >= len(*todos) {
		err := errors.New("Invalide index")
		fmt.Println(err)
		return err
	}
	return nil
}

func (todos *Todos) delete(index int) error {
	t := *todos

	if err := t.validateIndex(index); err != nil {
		return err
	}

	*todos = append(t[:index], t[index+1:]...)
	todos.sortByCompletion()
	return nil
}

func (todos *Todos) toggle(index int) error {
	t := *todos

	if err := t.validateIndex(index); err != nil {
		return err
	}

	isCompleted := t[index].Completed

	if !isCompleted {
		completionTime := time.Now()
		t[index].CompletedAt = &completionTime
	}

	t[index].Completed = !isCompleted

	todos.sortByCompletion()

	return nil
}

func (todos *Todos) edit(index int, title string) error {
	t := *todos

	if err := t.validateIndex(index); err != nil {
		return err
	}

	t[index].Title = title

	return nil
}

func (todos *Todos) clear() {
	for i := len(*todos) - 1; i >= 0; i-- {
		if (*todos)[i].Completed {
			todos.delete(i)
		}
	}
	todos.sortByCompletion()

}

func (todos *Todos) print() {
	todos.sortByCompletion()
	tab := table.New(os.Stdout)
	tab.SetRowLines(true)
	tab.SetHeaders("#", "Title", "Completed", "Created At", "Completed At")
	tab.SetHeaderStyle(table.StyleBold)
	// tab.SetLineStyle(table.StyleBlue)
	tab.SetDividers(table.UnicodeRoundedDividers)
	completedCount := 0
	for index, t := range *todos {
		completed := "❌"
		completedAt := ""

		if t.Completed {
			completedCount++
			completed = "✅"
			if t.CompletedAt != nil {
				completedAt = t.CompletedAt.Format(time.RFC1123)
			}
		}
		tab.AddRow(strconv.Itoa(index), t.Title, completed, t.CreatedAt.Format(time.RFC1123), completedAt)
	}
	completedPercentage := ((completedCount * 100) / len(*todos))
	tab.SetFooters("", "", "", "Completion percentage:", fmt.Sprintf("%d%%", completedPercentage))
	tab.Render()
}
