# weeek-mcp-go

A read-only [Model Context Protocol](https://modelcontextprotocol.io/) server for WEEEK. It runs as a local Go process and communicates with an MCP client over standard input and output. It can browse projects and boards, find tasks, and calculate completion statistics.

## Build

Requires Go 1.26.12 or newer. From the repository root, run:

```sh
go build -o weeek-mcp-go .
```

## Connect an MCP client

Configure your client to launch the binary as a stdio server and provide a WEEEK API token through the `WEEEK_TOKEN` environment variable. Use your client's secret or environment settings when available. For clients that use an `mcpServers` configuration, the entry looks like this:

```json
{
  "mcpServers": {
    "weeek": {
      "command": "/absolute/path/to/weeek-mcp-go",
      "env": {
        "WEEEK_TOKEN": "YOUR_WEEEK_API_TOKEN"
      }
    }
  }
}
```

Use your own binary path and keep any configuration containing a real token outside version control. The server sends only GET requests to the WEEEK Public API and rejects HTTP redirects. Tool results may contain workspace data, such as task titles and descriptions. Use a client and model you trust to handle that data.

## Tools

| Tool | Purpose | Arguments |
| --- | --- | --- |
| `list_projects` | List projects available to the token. | None |
| `list_boards` | List the boards in a project. | `project_id` |
| `list_columns` | List the columns on a board. | `board_id` |
| `list_tasks` | List tasks on a board. | `board_id`, `limit`, `offset` |
| `get_task` | Get a task's details, including its description and board locations. | `task_id` |
| `search_tasks` | Search for tasks by text. | `query`, `limit`, `offset`. Optional `project_id`, `board_id` |
| `my_tasks` | List tasks assigned to the account associated with the token. | `limit`, `offset`. Optional `project_id`, `board_id`, `completed` |
| `board_summary` | Count tasks and completions on a board and break them down by column. | `board_id` |
| `project_summary` | Count unique tasks and completions across a project, with a breakdown by board. | `project_id` |

For paginated tools, use a `limit` of 1–50 and start at `offset: 0`. Advance the offset by the limit while `has_more` is true, even if `my_tasks` returns fewer tasks after filtering by assignee. In `my_tasks`, omit `completed` to include both states or set it to `true` or `false` to select one state.

Summaries fetch up to 20 pages of 50 tasks and report `partial: true` if pagination stops before the API indicates the last page. A task can appear on multiple boards or in multiple columns, so the sum of the breakdown can exceed the unique task total.

## Local checks

```sh
go test -race ./...
go vet ./...
go build -o weeek-mcp-go .
```

The HTTP client and MCP integration tests are in `tests/`. Unit tests that exercise private helpers live alongside the `internal/tools` package. All tests use synthetic data and run without a WEEEK token or account.

## License

MIT. See [LICENSE](LICENSE).
