package tools

import (
	"testing"

	"weeek-mcp/internal/weeek"
)

func intPtr(v int) *int { return &v }

func TestColumnNamesForTask(t *testing.T) {
	columnNames := map[int]string{
		1: "To Do",
		2: "In Progress",
		3: "Done",
	}

	t.Run("single location", func(t *testing.T) {
		task := weeek.Task{
			ID: 1,
			Locations: []weeek.TaskLocation{
				{BoardID: intPtr(10), BoardColumnID: intPtr(1)},
			},
		}
		names := columnNamesForTask(task, 10, columnNames)
		if len(names) != 1 || names[0] != "To Do" {
			t.Errorf("expected [To Do], got %v", names)
		}
	})

	t.Run("multiple locations on the same board", func(t *testing.T) {
		task := weeek.Task{
			ID: 1,
			Locations: []weeek.TaskLocation{
				{BoardID: intPtr(10), BoardColumnID: intPtr(2)},
				{BoardID: intPtr(10), BoardColumnID: intPtr(1)},
			},
		}
		names := columnNamesForTask(task, 10, columnNames)
		if len(names) != 2 || names[0] != "In Progress" || names[1] != "To Do" {
			t.Errorf("expected [In Progress, To Do], got %v", names)
		}
	})

	t.Run("locations on other boards are skipped", func(t *testing.T) {
		task := weeek.Task{
			ID: 1,
			Locations: []weeek.TaskLocation{
				{BoardID: intPtr(20), BoardColumnID: intPtr(1)},
				{BoardID: intPtr(10), BoardColumnID: intPtr(3)},
			},
		}
		names := columnNamesForTask(task, 10, columnNames)
		if len(names) != 1 || names[0] != "Done" {
			t.Errorf("expected [Done], got %v", names)
		}
	})

	t.Run("unknown column is skipped", func(t *testing.T) {
		task := weeek.Task{
			ID: 1,
			Locations: []weeek.TaskLocation{
				{BoardID: intPtr(10), BoardColumnID: intPtr(99)},
				{BoardID: intPtr(10), BoardColumnID: intPtr(1)},
			},
		}
		names := columnNamesForTask(task, 10, columnNames)
		if len(names) != 1 || names[0] != "To Do" {
			t.Errorf("expected [To Do], got %v", names)
		}
	})

	t.Run("nullable IDs are skipped", func(t *testing.T) {
		task := weeek.Task{
			ID: 1,
			Locations: []weeek.TaskLocation{
				{BoardID: nil, BoardColumnID: intPtr(1)},
				{BoardID: intPtr(10), BoardColumnID: nil},
				{BoardID: intPtr(10), BoardColumnID: intPtr(2)},
			},
		}
		names := columnNamesForTask(task, 10, columnNames)
		if len(names) != 1 || names[0] != "In Progress" {
			t.Errorf("expected [In Progress], got %v", names)
		}
	})

	t.Run("duplicate columns are deduplicated", func(t *testing.T) {
		task := weeek.Task{
			ID: 1,
			Locations: []weeek.TaskLocation{
				{BoardID: intPtr(10), BoardColumnID: intPtr(1)},
				{BoardID: intPtr(10), BoardColumnID: intPtr(1)},
			},
		}
		names := columnNamesForTask(task, 10, columnNames)
		if len(names) != 1 || names[0] != "To Do" {
			t.Errorf("expected [To Do], got %v", names)
		}
	})
}
