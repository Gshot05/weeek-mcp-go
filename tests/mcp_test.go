package tests

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"weeek-mcp/internal/tools"
)

func newToolSession(t *testing.T, handlers map[string]func(http.ResponseWriter, *http.Request)) (context.Context, *mcp.ClientSession) {
	t.Helper()
	mux := http.NewServeMux()
	for path, handler := range handlers {
		mux.HandleFunc(path, handler)
	}
	api := httptest.NewServer(mux)
	t.Cleanup(api.Close)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancel)
	server := mcp.NewServer(&mcp.Implementation{Name: "test-server", Version: "test"}, nil)
	tools.Register(server, newTestClient(t, api.URL))
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("connect server: %v", err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("connect client: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return ctx, session
}

func writeJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, body)
}

func callTool[Output any](t *testing.T, ctx context.Context, session *mcp.ClientSession, name string, args any) Output {
	t.Helper()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("call %s: %v", name, err)
	}
	if result.IsError {
		t.Fatalf("%s returned a tool error: %+v", name, result.Content)
	}
	if result.StructuredContent == nil {
		t.Fatalf("%s returned no structured output", name)
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var output Output
	if err := json.Unmarshal(data, &output); err != nil {
		t.Fatal(err)
	}
	return output
}

func TestListProjectsToolMapping(t *testing.T) {
	ctx, session := newToolSession(t, map[string]func(http.ResponseWriter, *http.Request){
		"/tm/projects": func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, `{"success":true,"projects":[{"id":1,"name":"Example project"},{"id":2,"name":"Another project"}]}`)
		},
	})

	got := callTool[tools.ListProjectsOutput](t, ctx, session, "list_projects", nil)
	want := []tools.Project{{ID: 1, Name: "Example project"}, {ID: 2, Name: "Another project"}}
	if !slices.Equal(got.Projects, want) {
		t.Errorf("projects = %+v, want %+v", got.Projects, want)
	}
}

func TestListBoardsToolMapping(t *testing.T) {
	ctx, session := newToolSession(t, map[string]func(http.ResponseWriter, *http.Request){
		"/tm/boards": func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("projectId") != "7" {
				t.Errorf("board query = %v, want projectId=7", r.URL.Query())
			}
			writeJSON(w, `{"success":true,"boards":[{"id":1,"name":"Example board","projectId":7},{"id":2,"name":"Another board","projectId":7}]}`)
		},
	})

	got := callTool[tools.ListBoardsOutput](t, ctx, session, "list_boards", tools.ListBoardsInput{ProjectID: 7})
	want := []tools.Board{{ID: 1, Name: "Example board", ProjectID: 7}, {ID: 2, Name: "Another board", ProjectID: 7}}
	if !slices.Equal(got.Boards, want) {
		t.Errorf("boards = %+v, want %+v", got.Boards, want)
	}
}

func TestListBoardsToolRejectsInvalidProjectID(t *testing.T) {
	ctx, session := newToolSession(t, map[string]func(http.ResponseWriter, *http.Request){
		"/tm/boards": func(w http.ResponseWriter, r *http.Request) {
			t.Error("an invalid project ID reached the API")
			w.WriteHeader(http.StatusBadRequest)
		},
	})

	for _, projectID := range []int{0, -1} {
		result, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "list_boards",
			Arguments: tools.ListBoardsInput{ProjectID: projectID},
		})
		if err != nil {
			t.Fatalf("call list_boards: %v", err)
		}
		if !result.IsError || len(result.Content) != 1 {
			t.Fatalf("expected a tool error for project ID %d, got %+v", projectID, result)
		}
		message, ok := result.Content[0].(*mcp.TextContent)
		if !ok || !strings.Contains(message.Text, "project_id must be positive") {
			t.Errorf("unexpected error for project ID %d: %+v", projectID, result.Content)
		}
	}
}

func TestListColumnsTool(t *testing.T) {
	ctx, session := newToolSession(t, map[string]func(http.ResponseWriter, *http.Request){
		"/tm/board-columns": func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("boardId") != "10" {
				t.Errorf("column query = %v, want boardId=10", r.URL.Query())
			}
			writeJSON(w, `{"success":true,"boardColumns":[{"id":1,"name":"To Do","boardId":10},{"id":2,"name":"Done","boardId":10}]}`)
		},
	})

	got := callTool[tools.ListColumnsOutput](t, ctx, session, "list_columns", tools.ListColumnsInput{BoardID: 10})
	want := []tools.Column{{ID: 1, Name: "To Do"}, {ID: 2, Name: "Done"}}
	if !slices.Equal(got.Columns, want) {
		t.Errorf("columns = %+v, want %+v", got.Columns, want)
	}
}

func TestListTasksToolMapping(t *testing.T) {
	ctx, session := newToolSession(t, map[string]func(http.ResponseWriter, *http.Request){
		"/tm/tasks": func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("boardId") != "1" || q.Get("perPage") != "10" || q.Get("offset") != "5" {
				t.Errorf("unexpected task query: %v", q)
			}
			writeJSON(w, `{"success":true,"hasMore":true,"tasks":[
				{"id":100,"title":"Task A","locations":[{"boardId":1,"boardColumnId":1}]},
				{"id":101,"title":"Task B","isCompleted":true,"locations":[{"boardId":1,"boardColumnId":2},{"boardId":1,"boardColumnId":1}]},
				{"id":102,"title":"Task C","locations":[{"boardId":1,"boardColumnId":null}]}
			]}`)
		},
		"/tm/board-columns": func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, `{"success":true,"boardColumns":[{"id":1,"name":"To Do"},{"id":2,"name":"In Progress"}]}`)
		},
	})

	got := callTool[tools.ListTasksOutput](t, ctx, session, "list_tasks", tools.ListTasksInput{BoardID: 1, Limit: 10, Offset: 5})
	want := []tools.Task{
		{ID: 100, Title: "Task A", ColumnNames: []string{"To Do"}},
		{ID: 101, Title: "Task B", ColumnNames: []string{"In Progress", "To Do"}, IsCompleted: true},
		{ID: 102, Title: "Task C", ColumnNames: []string{}},
	}
	if !got.HasMore || len(got.Tasks) != len(want) {
		t.Fatalf("unexpected task list: %+v", got)
	}
	for i, expected := range want {
		task := got.Tasks[i]
		if task.ID != expected.ID || task.Title != expected.Title || task.IsCompleted != expected.IsCompleted ||
			task.ColumnNames == nil || !slices.Equal(task.ColumnNames, expected.ColumnNames) {
			t.Errorf("task = %+v, want %+v", task, expected)
		}
	}
}

func TestGetTaskWithNoColumn(t *testing.T) {
	ctx, session := newToolSession(t, map[string]func(http.ResponseWriter, *http.Request){
		"/tm/tasks/1": func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, `{"success":true,"task":{
				"id":1,"title":"Example task","description":"<p>Plan &amp; review</p>",
				"assignees":[],"locations":[{"boardId":10,"boardColumnId":null}]
			}}`)
		},
		"/tm/board-columns": func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, `{"success":true,"boardColumns":[]}`)
		},
	})

	got := callTool[tools.GetTaskOutput](t, ctx, session, "get_task", tools.GetTaskInput{TaskID: 1})
	if got.Description != "Plan & review" || len(got.Locations) != 1 {
		t.Fatalf("unexpected task: %+v", got)
	}
	location := got.Locations[0]
	if location.BoardID == nil || *location.BoardID != 10 || location.ColumnID != nil || location.Column != "" {
		t.Errorf("unexpected location: %+v", location)
	}
}

func TestGetTaskCancellationReachesColumnRequest(t *testing.T) {
	columnRequestStarted := make(chan struct{})
	columnRequestCanceled := make(chan struct{})
	releaseRequest := make(chan struct{})
	ctx, session := newToolSession(t, map[string]func(http.ResponseWriter, *http.Request){
		"/tm/tasks/1": func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, `{"success":true,"task":{"id":1,"locations":[{"boardId":10,"boardColumnId":100}]}}`)
		},
		"/tm/board-columns": func(w http.ResponseWriter, r *http.Request) {
			close(columnRequestStarted)
			select {
			case <-r.Context().Done():
				close(columnRequestCanceled)
			case <-releaseRequest:
			}
		},
	})
	t.Cleanup(func() { close(releaseRequest) })

	callCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	callFailed := make(chan bool, 1)
	go func() {
		result, err := session.CallTool(callCtx, &mcp.CallToolParams{
			Name:      "get_task",
			Arguments: tools.GetTaskInput{TaskID: 1},
		})
		callFailed <- err != nil || result.IsError
	}()

	select {
	case <-columnRequestStarted:
		cancel()
	case <-ctx.Done():
		t.Fatal("get_task never requested board columns")
	}
	select {
	case <-columnRequestCanceled:
	case <-ctx.Done():
		t.Fatal("cancellation did not reach the HTTP request")
	}
	select {
	case failed := <-callFailed:
		if !failed {
			t.Error("canceled get_task reported success")
		}
	case <-ctx.Done():
		t.Fatal("canceled get_task did not return")
	}
}

func TestSearchTasksWithoutFiltersKeepsLocations(t *testing.T) {
	var board10Requests, board20Requests atomic.Int32
	ctx, session := newToolSession(t, map[string]func(http.ResponseWriter, *http.Request){
		"/tm/tasks": func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("search") != "plan & review" || q.Has("projectId") || q.Has("boardId") {
				t.Errorf("unexpected search parameters: %v", q)
			}
			writeJSON(w, `{"success":true,"hasMore":true,"tasks":[{
				"id":1,"title":"Example task","locations":[
					{"boardId":10,"boardColumnId":100},
					{"boardId":10,"boardColumnId":100},
					{"boardId":20,"boardColumnId":200}
				]
			}]}`)
		},
		"/tm/board-columns": func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Query().Get("boardId") {
			case "10":
				board10Requests.Add(1)
				writeJSON(w, `{"success":true,"boardColumns":[{"id":100,"name":"To do"}]}`)
			case "20":
				board20Requests.Add(1)
				writeJSON(w, `{"success":true,"boardColumns":[{"id":200,"name":"Review"}]}`)
			default:
				t.Errorf("unexpected board: %s", r.URL.RawQuery)
				w.WriteHeader(http.StatusBadRequest)
			}
		},
	})

	got := callTool[tools.SearchTasksOutput](t, ctx, session, "search_tasks", tools.SearchTasksInput{Query: "plan & review", Limit: 10})
	if !got.HasMore || len(got.Tasks) != 1 {
		t.Fatalf("unexpected search result: %+v", got)
	}
	var columns []string
	for _, location := range got.Tasks[0].Locations {
		columns = append(columns, location.Column)
	}
	if !slices.Equal(columns, []string{"To do", "Review"}) {
		t.Errorf("unexpected task locations: %v", columns)
	}
	if first, second := board10Requests.Load(), board20Requests.Load(); first != 1 || second != 1 {
		t.Errorf("column requests per board = %d, %d; want 1, 1", first, second)
	}
}

func TestMyTasksCompletionFilterAndAssignees(t *testing.T) {
	incomplete, complete := false, true
	for _, tt := range []struct {
		name      string
		completed *bool
		wantQuery string
	}{
		{name: "omitted"},
		{name: "incomplete", completed: &incomplete, wantQuery: "0"},
		{name: "complete", completed: &complete, wantQuery: "1"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx, session := newToolSession(t, map[string]func(http.ResponseWriter, *http.Request){
				"/user/me": func(w http.ResponseWriter, r *http.Request) {
					writeJSON(w, `{"success":true,"user":{"id":"example-user"}}`)
				},
				"/tm/tasks": func(w http.ResponseWriter, r *http.Request) {
					q := r.URL.Query()
					if q.Get("userId") != "example-user" || q.Has("completed") != (tt.completed != nil) || q.Get("completed") != tt.wantQuery {
						t.Errorf("unexpected task parameters: %v", q)
					}
					writeJSON(w, `{"success":true,"hasMore":true,"tasks":[
						{"id":1,"assignees":["another-user","example-user"],"locations":[{"boardId":10,"boardColumnId":100}]},
						{"id":2,"authorId":"example-user","assignees":["another-user"]}
					]}`)
				},
				"/tm/board-columns": func(w http.ResponseWriter, r *http.Request) {
					writeJSON(w, `{"success":true,"boardColumns":[{"id":100,"name":"To do"}]}`)
				},
			})

			got := callTool[tools.MyTasksOutput](t, ctx, session, "my_tasks", tools.MyTasksInput{Limit: 10, Completed: tt.completed})
			if !got.HasMore || len(got.Tasks) != 1 || got.Tasks[0].ID != 1 {
				t.Fatalf("unexpected assigned tasks: %+v", got)
			}
			locations := got.Tasks[0].Locations
			if len(locations) != 1 || locations[0].Column != "To do" {
				t.Errorf("unexpected task locations: %+v", locations)
			}
		})
	}
}

func TestProjectSummaryCountsOnlyProjectBoards(t *testing.T) {
	ctx, session := newToolSession(t, map[string]func(http.ResponseWriter, *http.Request){
		"/tm/boards": func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, `{"success":true,"boards":[{"id":10,"projectId":7}]}`)
		},
		"/tm/tasks": func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Query().Get("offset") {
			case "0":
				writeJSON(w, `{"success":true,"hasMore":true,"tasks":[
					{"id":1,"isCompleted":true,"locations":[{"boardId":10,"boardColumnId":100},{"boardId":10,"boardColumnId":100},{"boardId":20}]},
					{"id":2,"locations":[{"boardId":20}]}
				]}`)
			case "50":
				writeJSON(w, `{"success":true,"hasMore":false,"tasks":[
					{"id":1,"isCompleted":true,"locations":[{"boardId":10,"boardColumnId":100}]},
					{"id":3,"locations":[{"boardId":10,"boardColumnId":null}]},
					{"id":4,"locations":[]}
				]}`)
			default:
				t.Errorf("unexpected offset: %s", r.URL.RawQuery)
				w.WriteHeader(http.StatusBadRequest)
			}
		},
		"/tm/board-columns": func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, `{"success":true,"boardColumns":[{"id":100,"name":"Done"},{"id":101,"name":"To do"}]}`)
		},
	})

	got := callTool[tools.ProjectSummaryOutput](t, ctx, session, "project_summary", tools.ProjectSummaryInput{ProjectID: 7})
	if got.Partial || got.TotalTasks != 4 || got.Completed != 1 || got.NoBoardTasks != 2 || got.CompletionPct != 25 {
		t.Errorf("unexpected project summary: %+v", got)
	}
	if len(got.Boards) != 1 {
		t.Fatalf("unexpected boards: %+v", got.Boards)
	}
	board := got.Boards[0]
	if board.BoardID != 10 || board.TotalTasks != 2 || board.NoColumnTasks != 1 || board.Completed != 1 {
		t.Errorf("unexpected board summary: %+v", board)
	}
	wantColumns := []struct {
		id    int
		name  string
		count int
	}{
		{id: 100, name: "Done", count: 1},
		{id: 101, name: "To do", count: 0},
	}
	if len(board.Columns) != len(wantColumns) {
		t.Fatalf("unexpected column counts: %+v", board.Columns)
	}
	for i, want := range wantColumns {
		column := board.Columns[i]
		if column.ColumnID != want.id || column.ColumnName != want.name || column.Count != want.count {
			t.Errorf("unexpected column: %+v, want %+v", column, want)
		}
	}

	gotBoard := callTool[tools.BoardSummaryOutput](t, ctx, session, "board_summary", tools.BoardSummaryInput{BoardID: 10})
	if gotBoard.Partial || gotBoard.BoardID != 10 || gotBoard.TotalTasks != 2 || gotBoard.Completed != 1 ||
		gotBoard.NotCompleted != 1 || gotBoard.NoColumnTasks != 1 || gotBoard.CompletionPct != 50 ||
		!slices.Equal(gotBoard.Columns, board.Columns) {
		t.Errorf("unexpected standalone board summary: %+v", gotBoard)
	}
}
