package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"weeek-mcp/internal/weeek"
)

// Register adds the WEEEK tools to the server.
func Register(server *mcp.Server, client *weeek.Client) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_projects",
		Description: "List WEEEK projects",
	}, listProjects(client))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_boards",
		Description: "List boards of a WEEEK project",
	}, listBoards(client))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_columns",
		Description: "List columns of a WEEEK board",
	}, listColumns(client))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_tasks",
		Description: "List tasks of a WEEEK board",
	}, listTasks(client))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_task",
		Description: "Get a single WEEEK task by ID",
	}, getTask(client))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "search_tasks",
		Description: "Search WEEEK tasks by a query string",
	}, searchTasks(client))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "my_tasks",
		Description: "List tasks assigned to the current user",
	}, myTasks(client))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "board_summary",
		Description: "Get a summary of tasks on a WEEEK board",
	}, boardSummaryTool(client))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "project_summary",
		Description: "Get a summary of tasks in a WEEEK project",
	}, projectSummary(client))
}
