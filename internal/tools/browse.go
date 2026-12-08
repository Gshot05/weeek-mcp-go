package tools

import (
	"context"
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"weeek-mcp/internal/weeek"
)

// ListProjectsOutput is the output for the list_projects tool.
type ListProjectsOutput struct {
	Projects []Project `json:"projects" jsonschema:"the WEEEK projects"`
}

// Project is a project returned by the list_projects tool.
type Project struct {
	ID   int    `json:"id" jsonschema:"the project ID"`
	Name string `json:"name" jsonschema:"the project name"`
}

// ListBoardsInput is the input for the list_boards tool.
type ListBoardsInput struct {
	ProjectID int `json:"project_id" jsonschema:"the ID of the project"`
}

// Board is a board returned by the list_boards tool.
type Board struct {
	ID        int    `json:"id" jsonschema:"the board ID"`
	Name      string `json:"name" jsonschema:"the board name"`
	ProjectID int    `json:"project_id" jsonschema:"the ID of the project the board belongs to"`
}

// ListBoardsOutput is the output for the list_boards tool.
type ListBoardsOutput struct {
	Boards []Board `json:"boards" jsonschema:"the project boards"`
}

// ListColumnsInput is the input for the list_columns tool.
type ListColumnsInput struct {
	BoardID int `json:"board_id" jsonschema:"the ID of the board"`
}

// Column is a column returned by the list_columns tool.
type Column struct {
	ID   int    `json:"id" jsonschema:"the column ID"`
	Name string `json:"name" jsonschema:"the column name"`
}

// ListColumnsOutput is the output for the list_columns tool.
type ListColumnsOutput struct {
	Columns []Column `json:"columns" jsonschema:"the board columns"`
}

func listProjects(client *weeek.Client) mcp.ToolHandlerFor[any, ListProjectsOutput] {
	return func(ctx context.Context, req *mcp.CallToolRequest, _ any) (*mcp.CallToolResult, ListProjectsOutput, error) {
		projects, err := client.ListProjects(ctx)
		if err != nil {
			return nil, ListProjectsOutput{}, fmt.Errorf("list projects: %w", err)
		}

		result := make([]Project, 0, len(projects))
		for _, p := range projects {
			result = append(result, Project{ID: p.ID, Name: p.Name})
		}
		return nil, ListProjectsOutput{Projects: result}, nil
	}
}

func listBoards(client *weeek.Client) mcp.ToolHandlerFor[ListBoardsInput, ListBoardsOutput] {
	return func(ctx context.Context, req *mcp.CallToolRequest, input ListBoardsInput) (*mcp.CallToolResult, ListBoardsOutput, error) {
		if input.ProjectID <= 0 {
			return nil, ListBoardsOutput{}, errors.New("project_id must be positive")
		}

		boards, err := client.ListBoards(ctx, input.ProjectID)
		if err != nil {
			return nil, ListBoardsOutput{}, fmt.Errorf("list boards: %w", err)
		}

		result := make([]Board, 0, len(boards))
		for _, b := range boards {
			result = append(result, Board{ID: b.ID, Name: b.Name, ProjectID: b.ProjectID})
		}
		return nil, ListBoardsOutput{Boards: result}, nil
	}
}

func listColumns(client *weeek.Client) mcp.ToolHandlerFor[ListColumnsInput, ListColumnsOutput] {
	return func(ctx context.Context, req *mcp.CallToolRequest, input ListColumnsInput) (*mcp.CallToolResult, ListColumnsOutput, error) {
		if input.BoardID <= 0 {
			return nil, ListColumnsOutput{}, errors.New("board_id must be positive")
		}

		columns, err := client.ListColumns(ctx, input.BoardID)
		if err != nil {
			return nil, ListColumnsOutput{}, fmt.Errorf("list columns: %w", err)
		}

		result := make([]Column, 0, len(columns))
		for _, c := range columns {
			result = append(result, Column{ID: c.ID, Name: c.Name})
		}
		return nil, ListColumnsOutput{Columns: result}, nil
	}
}
