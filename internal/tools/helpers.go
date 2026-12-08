package tools

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"html"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"weeek-mcp/internal/weeek"
)

const (
	// maxAutoPages limits automatic pagination per tool call.
	maxAutoPages = 20
	// pageLimit is the perPage value used for automatic pagination.
	pageLimit = 50
	// maxDescriptionRunes limits the task description length.
	maxDescriptionRunes = 8000
	// toolTimeout limits the total time for a tool that makes multiple requests.
	toolTimeout = 60 * time.Second
)

// TaskLocation is a location of a task on a board.
type TaskLocation struct {
	BoardID   *int   `json:"board_id" jsonschema:"the ID of the board, null if unknown"`
	ColumnID  *int   `json:"column_id" jsonschema:"the ID of the board column, null if unknown"`
	Column    string `json:"column" jsonschema:"the name of the board column, empty if unknown"`
	ProjectID *int   `json:"project_id" jsonschema:"the ID of the project, null if unknown"`
}

// columnNamesMap builds a map of column ID to column name.
func columnNamesMap(columns []weeek.BoardColumn) map[int]string {
	names := make(map[int]string, len(columns))
	for _, c := range columns {
		names[c.ID] = c.Name
	}
	return names
}

// locationsForTask returns the locations of the task on the given board,
// using the task locations as the primary source. Unknown columns are
// reported with an empty name. Duplicate columns are deduplicated.
func locationsForTask(t weeek.Task, boardID int, columnNames map[int]string) []TaskLocation {
	if boardID == 0 {
		result := make([]TaskLocation, 0, len(t.Locations))
		seen := make(map[[3]int]bool)

		for _, loc := range t.Locations {
			key := [3]int{}
			for i, id := range []*int{
				loc.ProjectID, loc.BoardID, loc.BoardColumnID,
			} {
				if id != nil {
					key[i] = *id
				}
			}

			if seen[key] {
				continue
			}
			seen[key] = true

			name := ""
			if loc.BoardColumnID != nil {
				name = columnNames[*loc.BoardColumnID]
			}

			result = append(result, TaskLocation{
				ProjectID: loc.ProjectID,
				BoardID:   loc.BoardID,
				ColumnID:  loc.BoardColumnID,
				Column:    name,
			})
		}

		return result
	}

	seen := make(map[int]bool)
	locations := make([]TaskLocation, 0, len(t.Locations))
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
		locations = append(locations, TaskLocation{
			BoardID:   loc.BoardID,
			ColumnID:  loc.BoardColumnID,
			Column:    columnNames[id],
			ProjectID: loc.ProjectID,
		})
	}
	return locations
}

// stripHTML removes HTML tags and decodes HTML entities.
func stripHTML(s string) string {
	s = regexp.MustCompile(`<[^>]*>`).ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return strings.Join(strings.Fields(s), " ")
}

// truncateRunes truncates s to at most maxRunes runes and reports whether
// the text was truncated.
func truncateRunes(s string, maxRunes int) (string, bool) {
	if utf8.RuneCountInString(s) <= maxRunes {
		return s, false
	}
	return string([]rune(s)[:maxRunes]), true
}

// completionPercent returns the completion percentage.
// It returns 0 when total is zero.
func completionPercent(completed, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(completed) / float64(total) * 100
}

// fetchAllTasks fetches all pages of tasks for the given filter.
// fetch builds the endpoint for the given offset. It stops when hasMore is
// false, when maxAutoPages pages are fetched, or when a page returns no
// progress (no new tasks). It returns partial=true if the data may be
// incomplete.
func fetchAllTasks(ctx context.Context, fetch func(offset int) ([]weeek.Task, bool, error)) (tasks []weeek.Task, partial bool, err error) {
	tasks = []weeek.Task{}
	seen := make(map[int]bool)
	offset := 0
	for page := 0; page < maxAutoPages; page++ {
		if err := ctx.Err(); err != nil {
			return nil, false, err
		}
		pageTasks, hasMore, err := fetch(offset)
		if err != nil {
			return nil, false, err
		}
		newCount := 0
		for _, t := range pageTasks {
			if !seen[t.ID] {
				seen[t.ID] = true
				newCount++
				tasks = append(tasks, t)
			}
		}
		if !hasMore {
			return tasks, false, nil
		}
		if newCount == 0 {
			// No progress: stop to avoid an infinite loop.
			return tasks, true, nil
		}
		offset += pageLimit
	}
	return tasks, true, nil
}

// fetchAllPagesForBoard fetches all pages of tasks of the given board.
func fetchAllPagesForBoard(ctx context.Context, client *weeek.Client, boardID int) ([]weeek.Task, bool, error) {
	return fetchAllTasks(ctx, func(offset int) ([]weeek.Task, bool, error) {
		return client.ListTasks(ctx, boardID, pageLimit, offset)
	})
}

// fetchAllPagesForProject fetches all pages of tasks of the given project.
func fetchAllPagesForProject(ctx context.Context, client *weeek.Client, projectID int) ([]weeek.Task, bool, error) {
	return fetchAllTasks(ctx, func(offset int) ([]weeek.Task, bool, error) {
		return client.ListProjectTasks(ctx, projectID, pageLimit, offset)
	})
}

// validateLimitOffset validates the limit and offset parameters.
func validateLimitOffset(limit, offset int) error {
	if limit < 1 || limit > 50 {
		return errors.New("limit must be between 1 and 50")
	}
	if offset < 0 {
		return errors.New("offset must be non-negative")
	}
	return nil
}

// compactTask is a compact task representation used in list outputs.
type compactTask struct {
	ID          int            `json:"id" jsonschema:"the task ID"`
	Title       string         `json:"title" jsonschema:"the task title"`
	Locations   []TaskLocation `json:"locations" jsonschema:"the task locations on boards"`
	IsCompleted bool           `json:"is_completed" jsonschema:"whether the task is completed"`
	Priority    int            `json:"priority" jsonschema:"the task priority"`
	DueDate     *string        `json:"due_date" jsonschema:"the task due date, null if not set"`
	DueDateTime *string        `json:"due_date_time" jsonschema:"the task due date and time, null if not set"`
}

// toCompactTask converts a task to a compact representation.
func toCompactTask(t weeek.Task, boardID int, columnNames map[int]string) compactTask {
	return compactTask{
		ID:          t.ID,
		Title:       t.Title,
		Locations:   locationsForTask(t, boardID, columnNames),
		IsCompleted: t.IsCompleted,
		Priority:    t.Priority,
		DueDate:     t.DueDate,
		DueDateTime: t.DueDateTime,
	}
}

// columnCount is the number of tasks in a board column.
type columnCount struct {
	ColumnID   int    `json:"column_id" jsonschema:"the column ID"`
	ColumnName string `json:"column_name" jsonschema:"the column name"`
	Count      int    `json:"count" jsonschema:"the number of tasks in the column"`
}

// boardSummary is the summary of a single board.
type boardSummary struct {
	BoardID       int           `json:"board_id" jsonschema:"the board ID"`
	TotalTasks    int           `json:"total_tasks" jsonschema:"the number of unique tasks on the board"`
	Completed     int           `json:"completed" jsonschema:"the number of completed tasks"`
	NotCompleted  int           `json:"not_completed" jsonschema:"the number of not completed tasks"`
	Columns       []columnCount `json:"columns" jsonschema:"the number of tasks per column, including empty columns"`
	NoColumnTasks int           `json:"no_column_tasks" jsonschema:"the number of tasks without a column"`
}

// countBoardTasks counts unique tasks, completed tasks and per-column counts
// for the given board. A task with multiple locations may be counted in
// several columns, so the column sums may exceed the unique task count.
func countBoardTasks(tasks []weeek.Task, boardID int, columnNames map[int]string) boardSummary {
	seen := make(map[int]bool)
	completed := 0
	total := 0
	columnCounts := make(map[int]int)
	noColumn := 0
	for _, t := range tasks {
		if seen[t.ID] {
			continue
		}

		onBoard := false
		taskColumns := make(map[int]bool)

		for _, loc := range t.Locations {
			if loc.BoardID == nil || *loc.BoardID != boardID {
				continue
			}

			onBoard = true

			if loc.BoardColumnID != nil {
				taskColumns[*loc.BoardColumnID] = true
			}
		}

		if !onBoard {
			continue
		}

		seen[t.ID] = true
		total++

		if t.IsCompleted {
			completed++
		}

		if len(taskColumns) == 0 {
			noColumn++
		}

		for id := range taskColumns {
			columnCounts[id]++
		}
	}

	columns := make([]columnCount, 0, len(columnNames))
	for id, name := range columnNames {
		columns = append(columns, columnCount{ColumnID: id, ColumnName: name, Count: columnCounts[id]})
	}
	// Include counts for columns not present in the column list.
	for id, count := range columnCounts {
		if _, ok := columnNames[id]; !ok {
			columns = append(columns, columnCount{ColumnID: id, ColumnName: "", Count: count})
		}
	}
	sortColumnCounts(columns)

	return boardSummary{
		BoardID:       boardID,
		TotalTasks:    total,
		Completed:     completed,
		NotCompleted:  total - completed,
		Columns:       columns,
		NoColumnTasks: noColumn,
	}
}

// sortColumnCounts sorts columns by ID for deterministic output.
func sortColumnCounts(columns []columnCount) {
	slices.SortFunc(columns, func(a, b columnCount) int {
		return cmp.Compare(a.ColumnID, b.ColumnID)
	})
}

// fetchColumns fetches the columns of the given board once.
func fetchColumns(ctx context.Context, client *weeek.Client, boardID int) (map[int]string, error) {
	columns, err := client.ListColumns(ctx, boardID)
	if err != nil {
		return nil, fmt.Errorf("list columns: %w", err)
	}
	return columnNamesMap(columns), nil
}

// fetchTaskColumnNames fetches column names once per board referenced by the tasks.
func fetchTaskColumnNames(ctx context.Context, client *weeek.Client, tasks []weeek.Task) (map[int]string, error) {
	columnNames := make(map[int]string)
	seenBoards := make(map[int]bool)
	for _, task := range tasks {
		for _, loc := range task.Locations {
			if loc.BoardID == nil || seenBoards[*loc.BoardID] {
				continue
			}
			boardID := *loc.BoardID
			seenBoards[boardID] = true
			names, err := fetchColumns(ctx, client, boardID)
			if err != nil {
				return nil, err
			}
			maps.Copy(columnNames, names)
		}
	}
	return columnNames, nil
}
