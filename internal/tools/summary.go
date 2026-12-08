package tools

import (
	"context"
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"weeek-mcp/internal/weeek"
)

// BoardSummaryInput is the input for the board_summary tool.
type BoardSummaryInput struct {
	BoardID int `json:"board_id" jsonschema:"the ID of the board, positive integer"`
}

// BoardSummaryOutput is the output for the board_summary tool.
type BoardSummaryOutput struct {
	BoardID       int           `json:"board_id" jsonschema:"the board ID"`
	TotalTasks    int           `json:"total_tasks" jsonschema:"the number of unique tasks"`
	Completed     int           `json:"completed" jsonschema:"the number of completed tasks"`
	NotCompleted  int           `json:"not_completed" jsonschema:"the number of not completed tasks"`
	CompletionPct float64       `json:"completion_percent" jsonschema:"the completion percentage"`
	Columns       []columnCount `json:"columns" jsonschema:"the number of tasks per column, including empty columns"`
	NoColumnTasks int           `json:"no_column_tasks" jsonschema:"the number of tasks without a column"`
	Partial       bool          `json:"partial" jsonschema:"whether the data may be incomplete"`
}

func boardSummaryTool(client *weeek.Client) mcp.ToolHandlerFor[BoardSummaryInput, BoardSummaryOutput] {
	return func(ctx context.Context, req *mcp.CallToolRequest, input BoardSummaryInput) (*mcp.CallToolResult, BoardSummaryOutput, error) {
		if input.BoardID <= 0 {
			return nil, BoardSummaryOutput{}, errors.New("board_id must be positive")
		}

		ctx, cancel := context.WithTimeout(ctx, toolTimeout)
		defer cancel()

		columnNames, err := fetchColumns(ctx, client, input.BoardID)
		if err != nil {
			return nil, BoardSummaryOutput{}, err
		}

		tasks, partial, err := fetchAllPagesForBoard(ctx, client, input.BoardID)
		if err != nil {
			return nil, BoardSummaryOutput{}, fmt.Errorf("list tasks: %w", err)
		}

		summary := countBoardTasks(tasks, input.BoardID, columnNames)
		return nil, BoardSummaryOutput{
			BoardID:       summary.BoardID,
			TotalTasks:    summary.TotalTasks,
			Completed:     summary.Completed,
			NotCompleted:  summary.NotCompleted,
			CompletionPct: completionPercent(summary.Completed, summary.TotalTasks),
			Columns:       summary.Columns,
			NoColumnTasks: summary.NoColumnTasks,
			Partial:       partial,
		}, nil
	}
}

// ProjectSummaryInput is the input for the project_summary tool.
type ProjectSummaryInput struct {
	ProjectID int `json:"project_id" jsonschema:"the ID of the project, positive integer"`
}

// ProjectSummaryOutput is the output for the project_summary tool.
type ProjectSummaryOutput struct {
	ProjectID     int            `json:"project_id" jsonschema:"the project ID"`
	BoardCount    int            `json:"board_count" jsonschema:"the number of boards"`
	TotalTasks    int            `json:"total_tasks" jsonschema:"the number of unique tasks"`
	Completed     int            `json:"completed" jsonschema:"the number of completed tasks"`
	NotCompleted  int            `json:"not_completed" jsonschema:"the number of not completed tasks"`
	CompletionPct float64        `json:"completion_percent" jsonschema:"the completion percentage"`
	Boards        []boardSummary `json:"boards" jsonschema:"the summary of each board"`
	NoBoardTasks  int            `json:"no_board_tasks" jsonschema:"the number of tasks without a board"`
	Partial       bool           `json:"partial" jsonschema:"whether the data may be incomplete"`
}

func projectSummary(client *weeek.Client) mcp.ToolHandlerFor[ProjectSummaryInput, ProjectSummaryOutput] {
	return func(ctx context.Context, req *mcp.CallToolRequest, input ProjectSummaryInput) (*mcp.CallToolResult, ProjectSummaryOutput, error) {
		if input.ProjectID <= 0 {
			return nil, ProjectSummaryOutput{}, errors.New("project_id must be positive")
		}

		ctx, cancel := context.WithTimeout(ctx, toolTimeout)
		defer cancel()

		boards, err := client.ListBoards(ctx, input.ProjectID)
		if err != nil {
			return nil, ProjectSummaryOutput{}, fmt.Errorf("list boards: %w", err)
		}

		tasks, partial, err := fetchAllPagesForProject(ctx, client, input.ProjectID)
		if err != nil {
			return nil, ProjectSummaryOutput{}, fmt.Errorf("list tasks: %w", err)
		}

		boardIDs := make(map[int]bool, len(boards))
		for _, board := range boards {
			boardIDs[board.ID] = true
		}

		// Count unique tasks across the whole project.
		seen := make(map[int]bool)
		completed, total, noBoard := 0, 0, 0
		for _, t := range tasks {
			if seen[t.ID] {
				continue
			}
			seen[t.ID] = true
			total++
			if t.IsCompleted {
				completed++
			}
			hasBoard := false
			for _, loc := range t.Locations {
				if loc.BoardID != nil && boardIDs[*loc.BoardID] {
					hasBoard = true
					break
				}
			}
			if !hasBoard {
				noBoard++
			}
		}

		// Per-board summaries. Columns are fetched once per board.
		boardSummaries := make([]boardSummary, 0, len(boards))
		for _, b := range boards {
			columnNames, err := fetchColumns(ctx, client, b.ID)
			if err != nil {
				return nil, ProjectSummaryOutput{}, err
			}
			boardSummaries = append(boardSummaries, countBoardTasks(tasks, b.ID, columnNames))
		}

		return nil, ProjectSummaryOutput{
			ProjectID:     input.ProjectID,
			BoardCount:    len(boards),
			TotalTasks:    total,
			Completed:     completed,
			NotCompleted:  total - completed,
			CompletionPct: completionPercent(completed, total),
			Boards:        boardSummaries,
			NoBoardTasks:  noBoard,
			Partial:       partial,
		}, nil
	}
}
