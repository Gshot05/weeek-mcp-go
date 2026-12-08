package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"weeek-mcp/internal/weeek"
)

func newTestClient(t *testing.T, serverURL string) *weeek.Client {
	t.Helper()
	client, err := weeek.NewLoopbackClient("test-token", serverURL)
	if err != nil {
		t.Fatalf("NewLoopbackClient: %v", err)
	}
	return client
}

func TestListProjects(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/tm/projects" {
			t.Errorf("expected /tm/projects, got %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("missing or invalid Authorization header")
		}

		resp := weeek.ProjectsResponse{
			Success: true,
			Projects: []weeek.Project{
				{ID: 1, Name: "Example project"},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	projects, err := client.ListProjects(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(projects) != 1 {
		t.Fatalf("expected 1 project, got %d", len(projects))
	}
	if projects[0].ID != 1 || projects[0].Name != "Example project" {
		t.Errorf("unexpected project: %+v", projects[0])
	}
}

func TestListProjectsEmpty(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"success":true,"projects":[]}`)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	projects, err := client.ListProjects(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(projects) != 0 {
		t.Errorf("expected 0 projects, got %d", len(projects))
	}
}

func TestListProjectsSuccessFalse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"success":false}`)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	_, err := client.ListProjects(context.Background())
	if err == nil {
		t.Error("expected error for success=false")
	}
}

func TestListProjectsHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	_, err := client.ListProjects(context.Background())
	if err == nil {
		t.Error("expected error for HTTP 500")
	}
}

func TestListBoards(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/tm/boards" {
			t.Errorf("expected /tm/boards, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("projectId") != "1" {
			t.Errorf("expected projectId=1, got %s", r.URL.Query().Get("projectId"))
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("missing or invalid Authorization header")
		}

		resp := weeek.BoardsResponse{
			Success: true,
			Boards: []weeek.Board{
				{ID: 1, Name: "Example board", ProjectID: 1},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	boards, err := client.ListBoards(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(boards) != 1 {
		t.Fatalf("expected 1 board, got %d", len(boards))
	}
	if boards[0].ID != 1 || boards[0].Name != "Example board" || boards[0].ProjectID != 1 {
		t.Errorf("unexpected board: %+v", boards[0])
	}
}

func TestListBoardsEmpty(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"success":true,"boards":[]}`)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	boards, err := client.ListBoards(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(boards) != 0 {
		t.Errorf("expected 0 boards, got %d", len(boards))
	}
}

func TestListBoardsInvalidProjectID(t *testing.T) {
	client, err := weeek.NewClient("test-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, err = client.ListBoards(context.Background(), 0)
	if err == nil {
		t.Error("expected error for projectID=0")
	}

	_, err = client.ListBoards(context.Background(), -1)
	if err == nil {
		t.Error("expected error for projectID=-1")
	}
}

func TestListBoardsSuccessFalse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"success":false}`)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	_, err := client.ListBoards(context.Background(), 1)
	if err == nil {
		t.Error("expected error for success=false")
	}
}

func TestListBoardsHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	_, err := client.ListBoards(context.Background(), 1)
	if err == nil {
		t.Error("expected error for HTTP 500")
	}
}

func TestListColumns(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/tm/board-columns" {
			t.Errorf("expected /tm/board-columns, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("boardId") != "1" {
			t.Errorf("expected boardId=1, got %s", r.URL.Query().Get("boardId"))
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("missing or invalid Authorization header")
		}

		resp := weeek.BoardColumnsResponse{
			Success: true,
			BoardColumns: []weeek.BoardColumn{
				{ID: 1, Name: "To Do", BoardID: 1},
				{ID: 2, Name: "In Progress", BoardID: 1},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	columns, err := client.ListColumns(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(columns) != 2 {
		t.Fatalf("expected 2 columns, got %d", len(columns))
	}
	if columns[0].Name != "To Do" {
		t.Errorf("expected 'To Do', got '%s'", columns[0].Name)
	}
}

func TestListTasks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/tm/tasks" {
			t.Errorf("expected /tm/tasks, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("boardId") != "1" {
			t.Errorf("expected boardId=1, got %s", r.URL.Query().Get("boardId"))
		}
		if r.URL.Query().Get("perPage") != "10" {
			t.Errorf("expected perPage=10, got %s", r.URL.Query().Get("perPage"))
		}
		if r.URL.Query().Get("offset") != "0" {
			t.Errorf("expected offset=0, got %s", r.URL.Query().Get("offset"))
		}

		projectID := 1
		boardID := 1
		boardColumnID := 1
		resp := weeek.TasksResponse{
			Success: true,
			Tasks: []weeek.Task{
				{
					ID:            1,
					Title:         "Example Task",
					ProjectID:     &projectID,
					BoardID:       &boardID,
					BoardColumnID: &boardColumnID,
					IsCompleted:   false,
					Locations: []weeek.TaskLocation{
						{ProjectID: &projectID, BoardID: &boardID, BoardColumnID: &boardColumnID},
					},
				},
			},
			HasMore: true,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	tasks, hasMore, err := client.ListTasks(context.Background(), 1, 10, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if tasks[0].Title != "Example Task" {
		t.Errorf("expected 'Example Task', got '%s'", tasks[0].Title)
	}
	if !hasMore {
		t.Error("expected hasMore=true")
	}
}

func TestListTasksInvalidLimit(t *testing.T) {
	client, err := weeek.NewClient("test-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, _, err = client.ListTasks(context.Background(), 1, 0, 0)
	if err == nil {
		t.Error("expected error for limit=0")
	}

	_, _, err = client.ListTasks(context.Background(), 1, 51, 0)
	if err == nil {
		t.Error("expected error for limit=51")
	}
}

func TestListTasksInvalidOffset(t *testing.T) {
	client, err := weeek.NewClient("test-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, _, err = client.ListTasks(context.Background(), 1, 10, -1)
	if err == nil {
		t.Error("expected error for offset=-1")
	}
}

func TestListColumnsSuccessFalse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := weeek.BoardColumnsResponse{Success: false}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	_, err := client.ListColumns(context.Background(), 1)
	if err == nil {
		t.Error("expected error for success=false")
	}
}

func TestListTasksHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	_, _, err := client.ListTasks(context.Background(), 1, 10, 0)
	if err == nil {
		t.Error("expected error for HTTP 500")
	}
}

func TestContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Wait until the client cancels the request or the server shuts down.
		<-r.Context().Done()
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	_, err := client.ListColumns(ctx, 1)
	if err == nil {
		t.Error("expected error for cancelled context")
	}
}

func TestNullableIDs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := `{"success":true,"tasks":[{"id":1,"title":"Task","userId":"00000000-0000-4000-8000-000000000001","authorId":"00000000-0000-4000-8000-000000000003","dueDate":null,"dueDateTime":null,"assignees":["00000000-0000-4000-8000-000000000002","00000000-0000-4000-8000-000000000004"],"projectId":null,"boardId":null,"boardColumnId":null,"isCompleted":true,"locations":[{"projectId":1,"boardId":null,"boardColumnId":2}]}],"hasMore":false}`
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	tasks, hasMore, err := client.ListTasks(context.Background(), 1, 10, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if tasks[0].ProjectID != nil {
		t.Error("expected nil ProjectID")
	}
	if tasks[0].BoardID != nil {
		t.Error("expected nil BoardID")
	}
	if tasks[0].BoardColumnID != nil {
		t.Error("expected nil BoardColumnID")
	}
	if tasks[0].ID != 1 {
		t.Errorf("expected ID=1, got %d", tasks[0].ID)
	}
	if !tasks[0].IsCompleted {
		t.Error("expected IsCompleted=true")
	}
	if hasMore {
		t.Error("expected hasMore=false")
	}
	if tasks[0].DueDate != nil {
		t.Error("expected nil DueDate")
	}
	if tasks[0].DueDateTime != nil {
		t.Error("expected nil DueDateTime")
	}
	if tasks[0].UserID != "00000000-0000-4000-8000-000000000001" {
		t.Errorf("unexpected UserID: %s", tasks[0].UserID)
	}
	if tasks[0].AuthorID != "00000000-0000-4000-8000-000000000003" {
		t.Errorf("unexpected AuthorID: %s", tasks[0].AuthorID)
	}
	if len(tasks[0].Assignees) != 2 {
		t.Fatalf("expected 2 assignees, got %d", len(tasks[0].Assignees))
	}
	if tasks[0].Assignees[0] != "00000000-0000-4000-8000-000000000002" || tasks[0].Assignees[1] != "00000000-0000-4000-8000-000000000004" {
		t.Errorf("unexpected assignees: %v", tasks[0].Assignees)
	}
	if len(tasks[0].Locations) != 1 {
		t.Fatalf("expected 1 location, got %d", len(tasks[0].Locations))
	}
	if tasks[0].Locations[0].ProjectID == nil || *tasks[0].Locations[0].ProjectID != 1 {
		t.Error("expected location ProjectID=1")
	}
	if tasks[0].Locations[0].BoardID != nil {
		t.Error("expected nil location BoardID")
	}
	if tasks[0].Locations[0].BoardColumnID == nil || *tasks[0].Locations[0].BoardColumnID != 2 {
		t.Error("expected location BoardColumnID=2")
	}
}

func TestResponseTooLarge(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Write more than 4 MiB of data.
		chunk := strings.Repeat("a", 64*1024)
		for i := 0; i < 70; i++ { // 70 * 64 KiB > 4 MiB
			if _, err := fmt.Fprint(w, chunk); err != nil {
				return
			}
		}
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	_, err := client.ListColumns(context.Background(), 1)
	if err == nil {
		t.Fatal("expected error for oversized response")
	}
	if !strings.Contains(err.Error(), "response too large") {
		t.Errorf("expected 'response too large' error, got: %v", err)
	}
}

func TestRedirectsNotFollowed(t *testing.T) {
	var targetCalled bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetCalled = true
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/tm/board-columns", http.StatusFound)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	_, err := client.ListColumns(context.Background(), 1)
	if err == nil {
		t.Error("expected error for redirect response")
	}
	if targetCalled {
		t.Error("redirect target should not be called")
	}
}

func TestEmptyArrays(t *testing.T) {
	columnsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"success":true,"boardColumns":[]}`)
	}))
	defer columnsServer.Close()

	tasksServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"success":true,"tasks":[],"hasMore":false}`)
	}))
	defer tasksServer.Close()

	columnsClient := newTestClient(t, columnsServer.URL)
	columns, err := columnsClient.ListColumns(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(columns) != 0 {
		t.Errorf("expected 0 columns, got %d", len(columns))
	}

	tasksClient := newTestClient(t, tasksServer.URL)
	tasks, hasMore, err := tasksClient.ListTasks(context.Background(), 1, 10, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("expected 0 tasks, got %d", len(tasks))
	}
	if hasMore {
		t.Error("expected hasMore=false")
	}
}

func TestHasMoreFalse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"success":true,"tasks":[{"id":1,"title":"Task","projectId":1,"boardId":1,"boardColumnId":1,"isCompleted":false,"locations":[]}],"hasMore":false}`)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	tasks, hasMore, err := client.ListTasks(context.Background(), 1, 10, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if hasMore {
		t.Error("expected hasMore=false")
	}
}

func TestNewClientEmptyToken(t *testing.T) {
	client, err := weeek.NewClient("")
	if err == nil {
		t.Fatal("expected error for empty token")
	}
	if client != nil {
		t.Error("expected nil client for empty token")
	}
}
