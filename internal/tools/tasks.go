package tools

import (
	"context"
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"weeek-mcp/internal/weeek"
)

// ListTasksInput is the input for the list_tasks tool.
type ListTasksInput struct {
	BoardID int `json:"board_id" jsonschema:"the ID of the board"`
	Limit   int `json:"limit" jsonschema:"number of tasks to return, from 1 to 50"`
	Offset  int `json:"offset" jsonschema:"pagination offset, non-negative"`
}

// Task is a task returned by the list_tasks tool.
type Task struct {
	ID          int      `json:"id" jsonschema:"the task ID"`
	Title       string   `json:"title" jsonschema:"the task title"`
	ColumnNames []string `json:"column_names" jsonschema:"names of the board columns the task is in"`
	IsCompleted bool     `json:"is_completed" jsonschema:"whether the task is completed"`
}

// ListTasksOutput is the output for the list_tasks tool.
type ListTasksOutput struct {
	Tasks   []Task `json:"tasks" jsonschema:"the board tasks"`
	HasMore bool   `json:"has_more" jsonschema:"whether more tasks are available"`
}

func listTasks(client *weeek.Client) mcp.ToolHandlerFor[ListTasksInput, ListTasksOutput] {
	return func(ctx context.Context, req *mcp.CallToolRequest, input ListTasksInput) (*mcp.CallToolResult, ListTasksOutput, error) {
		if input.BoardID <= 0 {
			return nil, ListTasksOutput{}, errors.New("board_id must be positive")
		}
		if input.Limit < 1 || input.Limit > 50 {
			return nil, ListTasksOutput{}, errors.New("limit must be between 1 and 50")
		}
		if input.Offset < 0 {
			return nil, ListTasksOutput{}, errors.New("offset must be non-negative")
		}

		tasks, hasMore, err := client.ListTasks(ctx, input.BoardID, input.Limit, input.Offset)
		if err != nil {
			return nil, ListTasksOutput{}, fmt.Errorf("list tasks: %w", err)
		}

		columnNames, err := fetchColumns(ctx, client, input.BoardID)
		if err != nil {
			return nil, ListTasksOutput{}, err
		}

		result := make([]Task, 0, len(tasks))
		for _, t := range tasks {
			result = append(result, Task{
				ID:          t.ID,
				Title:       t.Title,
				ColumnNames: columnNamesForTask(t, input.BoardID, columnNames),
				IsCompleted: t.IsCompleted,
			})
		}
		return nil, ListTasksOutput{Tasks: result, HasMore: hasMore}, nil
	}
}

// columnNamesForTask returns the names of the columns of the given board
// that the task is located in, in the order of the task locations.
// Unknown columns are skipped.
func columnNamesForTask(t weeek.Task, boardID int, columnNames map[int]string) []string {
	seen := make(map[int]bool)
	names := make([]string, 0, len(t.Locations))
	for _, loc := range t.Locations {
		if loc.BoardID == nil || *loc.BoardID != boardID {
			continue
		}
		if loc.BoardColumnID == nil {
			continue
		}
		id := *loc.BoardColumnID
		if seen[id] {
			continue
		}
		seen[id] = true
		if name, ok := columnNames[id]; ok {
			names = append(names, name)
		}
	}
	return names
}

// GetTaskInput is the input for the get_task tool.
type GetTaskInput struct {
	TaskID int `json:"task_id" jsonschema:"the ID of the task, positive integer"`
}

// GetTaskOutput is the output for the get_task tool.
type GetTaskOutput struct {
	ID                   int            `json:"id" jsonschema:"the task ID"`
	Title                string         `json:"title" jsonschema:"the task title"`
	Description          string         `json:"description" jsonschema:"the plain-text task description"`
	DescriptionTruncated bool           `json:"description_truncated" jsonschema:"whether the description was truncated"`
	Priority             int            `json:"priority" jsonschema:"the task priority"`
	IsCompleted          bool           `json:"is_completed" jsonschema:"whether the task is completed"`
	DueDate              *string        `json:"due_date" jsonschema:"the task due date, null if not set"`
	DueDateTime          *string        `json:"due_date_time" jsonschema:"the task due date and time, null if not set"`
	ParentID             *int           `json:"parent_id" jsonschema:"the ID of the parent task, null if none"`
	Assignees            []string       `json:"assignees" jsonschema:"the UUIDs of the assignees"`
	Locations            []TaskLocation `json:"locations" jsonschema:"the task locations with column names"`
}

func getTask(client *weeek.Client) mcp.ToolHandlerFor[GetTaskInput, GetTaskOutput] {
	return func(ctx context.Context, req *mcp.CallToolRequest, input GetTaskInput) (*mcp.CallToolResult, GetTaskOutput, error) {
		if input.TaskID <= 0 {
			return nil, GetTaskOutput{}, errors.New("task_id must be positive")
		}

		ctx, cancel := context.WithTimeout(ctx, toolTimeout)
		defer cancel()

		task, err := client.GetTask(ctx, input.TaskID)
		if err != nil {
			return nil, GetTaskOutput{}, fmt.Errorf("get task: %w", err)
		}

		description, truncated := truncateRunes(stripHTML(task.Description), maxDescriptionRunes)

		columnNames, err := fetchTaskColumnNames(ctx, client, []weeek.Task{task})
		if err != nil {
			return nil, GetTaskOutput{}, err
		}

		locations := locationsForTask(task, 0, columnNames)

		return nil, GetTaskOutput{
			ID:                   task.ID,
			Title:                task.Title,
			Description:          description,
			DescriptionTruncated: truncated,
			Priority:             task.Priority,
			IsCompleted:          task.IsCompleted,
			DueDate:              task.DueDate,
			DueDateTime:          task.DueDateTime,
			ParentID:             task.ParentID,
			Assignees:            task.Assignees,
			Locations:            locations,
		}, nil
	}
}

// SearchTasksInput is the input for the search_tasks tool.
type SearchTasksInput struct {
	Query     string `json:"query" jsonschema:"the search query, non-empty"`
	ProjectID *int   `json:"project_id,omitempty" jsonschema:"optional project ID filter"`
	BoardID   *int   `json:"board_id,omitempty" jsonschema:"optional board ID filter"`
	Limit     int    `json:"limit" jsonschema:"number of tasks to return, from 1 to 50"`
	Offset    int    `json:"offset" jsonschema:"pagination offset, non-negative"`
}

// SearchTasksOutput is the output for the search_tasks tool.
type SearchTasksOutput struct {
	Tasks   []compactTask `json:"tasks" jsonschema:"the found tasks"`
	HasMore bool          `json:"has_more" jsonschema:"whether more tasks are available"`
}

func searchTasks(client *weeek.Client) mcp.ToolHandlerFor[SearchTasksInput, SearchTasksOutput] {
	return func(ctx context.Context, req *mcp.CallToolRequest, input SearchTasksInput) (*mcp.CallToolResult, SearchTasksOutput, error) {
		if input.Query == "" {
			return nil, SearchTasksOutput{}, errors.New("query must not be empty")
		}
		if err := validateLimitOffset(input.Limit, input.Offset); err != nil {
			return nil, SearchTasksOutput{}, err
		}
		projectID, boardID := 0, 0
		if input.ProjectID != nil {
			if *input.ProjectID <= 0 {
				return nil, SearchTasksOutput{}, errors.New("project_id must be positive")
			}
			projectID = *input.ProjectID
		}
		if input.BoardID != nil {
			if *input.BoardID <= 0 {
				return nil, SearchTasksOutput{}, errors.New("board_id must be positive")
			}
			boardID = *input.BoardID
		}

		ctx, cancel := context.WithTimeout(ctx, toolTimeout)
		defer cancel()

		tasks, hasMore, err := client.SearchTasks(ctx, input.Query, projectID, boardID, input.Limit, input.Offset)
		if err != nil {
			return nil, SearchTasksOutput{}, fmt.Errorf("search tasks: %w", err)
		}

		columnNames, err := fetchTaskColumnNames(ctx, client, tasks)
		if err != nil {
			return nil, SearchTasksOutput{}, err
		}

		result := make([]compactTask, 0, len(tasks))
		for _, t := range tasks {
			result = append(result, toCompactTask(t, 0, columnNames))
		}
		return nil, SearchTasksOutput{Tasks: result, HasMore: hasMore}, nil
	}
}

// MyTasksInput is the input for the my_tasks tool.
type MyTasksInput struct {
	ProjectID *int  `json:"project_id,omitempty" jsonschema:"optional project ID filter"`
	BoardID   *int  `json:"board_id,omitempty" jsonschema:"optional board ID filter"`
	Completed *bool `json:"completed,omitempty" jsonschema:"optional completion filter"`
	Limit     int   `json:"limit" jsonschema:"number of tasks to return, from 1 to 50"`
	Offset    int   `json:"offset" jsonschema:"pagination offset, non-negative"`
}

// MyTasksOutput is the output for the my_tasks tool.
type MyTasksOutput struct {
	Tasks   []compactTask `json:"tasks" jsonschema:"the tasks assigned to the current user"`
	HasMore bool          `json:"has_more" jsonschema:"whether more tasks are available"`
}

func myTasks(client *weeek.Client) mcp.ToolHandlerFor[MyTasksInput, MyTasksOutput] {
	return func(ctx context.Context, req *mcp.CallToolRequest, input MyTasksInput) (*mcp.CallToolResult, MyTasksOutput, error) {
		if err := validateLimitOffset(input.Limit, input.Offset); err != nil {
			return nil, MyTasksOutput{}, err
		}
		projectID, boardID := 0, 0
		if input.ProjectID != nil {
			if *input.ProjectID <= 0 {
				return nil, MyTasksOutput{}, errors.New("project_id must be positive")
			}
			projectID = *input.ProjectID
		}
		if input.BoardID != nil {
			if *input.BoardID <= 0 {
				return nil, MyTasksOutput{}, errors.New("board_id must be positive")
			}
			boardID = *input.BoardID
		}

		ctx, cancel := context.WithTimeout(ctx, toolTimeout)
		defer cancel()

		user, err := client.Me(ctx)
		if err != nil {
			return nil, MyTasksOutput{}, fmt.Errorf("get current user: %w", err)
		}

		tasks, hasMore, err := client.ListUserTasksFiltered(ctx, user.ID, projectID, boardID, input.Completed, input.Limit, input.Offset)
		if err != nil {
			return nil, MyTasksOutput{}, fmt.Errorf("list user tasks: %w", err)
		}

		assigned := make([]weeek.Task, 0, len(tasks))
		for _, task := range tasks {
			for _, assignee := range task.Assignees {
				if assignee == user.ID {
					assigned = append(assigned, task)
					break
				}
			}
		}
		tasks = assigned

		columnNames, err := fetchTaskColumnNames(ctx, client, tasks)
		if err != nil {
			return nil, MyTasksOutput{}, err
		}

		result := make([]compactTask, 0, len(tasks))
		for _, t := range tasks {
			result = append(result, toCompactTask(t, 0, columnNames))
		}
		return nil, MyTasksOutput{Tasks: result, HasMore: hasMore}, nil
	}
}
