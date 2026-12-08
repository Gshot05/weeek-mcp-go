package tests

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"weeek-mcp/internal/weeek"
)

func TestRequestErrorOmitsSearchQuery(t *testing.T) {
	client, err := weeek.NewLoopbackClient("test-token", "http://127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	const search = "private-search-example"
	_, _, err = client.SearchTasks(ctx, search, 0, 0, 10, 0)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if strings.Contains(err.Error(), search) {
		t.Error("transport error contains the search query")
	}
}

func intPtr(v int) *int { return &v }

func strPtr(v string) *string { return &v }

func TestGetTask(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/tm/tasks/42" {
			t.Errorf("expected /tm/tasks/42, got %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("missing or invalid Authorization header")
		}

		resp := struct {
			Success bool       `json:"success"`
			Task    weeek.Task `json:"task"`
		}{
			Success: true,
			Task: weeek.Task{
				ID:          42,
				Title:       "Example task",
				Description: "<p>Hello <b>world</b></p>",
				Priority:    2,
				IsCompleted: false,
				DueDate:     strPtr("2026-12-31"),
				DueDateTime: strPtr("2026-12-31T18:00:00+03:00"),
				ParentID:    intPtr(41),
				Assignees: []string{
					"00000000-0000-4000-8000-000000000001",
					"00000000-0000-4000-8000-000000000002",
				},
				UserID:   "00000000-0000-4000-8000-000000000003",
				AuthorID: "00000000-0000-4000-8000-000000000004",
				Locations: []weeek.TaskLocation{
					{BoardID: intPtr(1), BoardColumnID: intPtr(2)},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	task, err := client.GetTask(context.Background(), 42)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.ID != 42 {
		t.Errorf("expected ID=42, got %d", task.ID)
	}
	if task.Title != "Example task" {
		t.Errorf("unexpected title: %s", task.Title)
	}
	if task.Description != "<p>Hello <b>world</b></p>" {
		t.Errorf("unexpected description: %s", task.Description)
	}
	if task.Priority != 2 {
		t.Errorf("expected priority=2, got %d", task.Priority)
	}
	if task.DueDate == nil || *task.DueDate != "2026-12-31" {
		t.Errorf("unexpected dueDate: %v", task.DueDate)
	}
	if task.DueDateTime == nil || *task.DueDateTime != "2026-12-31T18:00:00+03:00" {
		t.Errorf("unexpected dueDateTime: %v", task.DueDateTime)
	}
	if task.ParentID == nil || *task.ParentID != 41 {
		t.Errorf("unexpected parentID: %v", task.ParentID)
	}
	if len(task.Assignees) != 2 {
		t.Fatalf("expected 2 assignees, got %d", len(task.Assignees))
	}
	if task.Assignees[0] != "00000000-0000-4000-8000-000000000001" || task.Assignees[1] != "00000000-0000-4000-8000-000000000002" {
		t.Errorf("unexpected assignees: %v", task.Assignees)
	}
	if task.UserID != "00000000-0000-4000-8000-000000000003" {
		t.Errorf("unexpected userID: %s", task.UserID)
	}
	if task.AuthorID != "00000000-0000-4000-8000-000000000004" {
		t.Errorf("unexpected authorID: %s", task.AuthorID)
	}
}

func TestGetTaskInvalidID(t *testing.T) {
	client, err := weeek.NewClient("test-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, err = client.GetTask(context.Background(), 0)
	if err == nil {
		t.Error("expected error for taskID=0")
	}

	_, err = client.GetTask(context.Background(), -1)
	if err == nil {
		t.Error("expected error for taskID=-1")
	}
}

func TestGetTaskSuccessFalse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"success":false}`)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	_, err := client.GetTask(context.Background(), 1)
	if err == nil {
		t.Error("expected error for success=false")
	}
}

func TestGetTaskHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	_, err := client.GetTask(context.Background(), 1)
	if err == nil {
		t.Error("expected error for HTTP 500")
	}
}

func TestSearchTasks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/tm/tasks" {
			t.Errorf("expected /tm/tasks, got %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("search") != "hello world" {
			t.Errorf("expected search=hello world, got %s", q.Get("search"))
		}
		if q.Get("projectId") != "7" {
			t.Errorf("expected projectId=7, got %s", q.Get("projectId"))
		}
		if q.Get("boardId") != "3" {
			t.Errorf("expected boardId=3, got %s", q.Get("boardId"))
		}
		if q.Get("perPage") != "10" {
			t.Errorf("expected perPage=10, got %s", q.Get("perPage"))
		}
		if q.Get("offset") != "20" {
			t.Errorf("expected offset=20, got %s", q.Get("offset"))
		}

		resp := weeek.TasksResponse{
			Success: true,
			Tasks: []weeek.Task{
				{ID: 1, Title: "Task A"},
			},
			HasMore: true,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	tasks, hasMore, err := client.SearchTasks(context.Background(), "hello world", 7, 3, 10, 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 1 || tasks[0].ID != 1 {
		t.Errorf("unexpected tasks: %+v", tasks)
	}
	if !hasMore {
		t.Error("expected hasMore=true")
	}
}

func TestSearchTasksOptionalFilters(t *testing.T) {
	var gotProjectID, gotBoardID string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		gotProjectID = q.Get("projectId")
		gotBoardID = q.Get("boardId")
		fmt.Fprint(w, `{"success":true,"tasks":[],"hasMore":false}`)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	_, _, err := client.SearchTasks(context.Background(), "query", 0, 0, 10, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotProjectID != "" {
		t.Errorf("expected no projectId param, got %s", gotProjectID)
	}
	if gotBoardID != "" {
		t.Errorf("expected no boardId param, got %s", gotBoardID)
	}
}

func TestSearchTasksEmptyQuery(t *testing.T) {
	client, err := weeek.NewClient("test-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, _, err = client.SearchTasks(context.Background(), "", 0, 0, 10, 0)
	if err == nil {
		t.Error("expected error for empty query")
	}
}

func TestSearchTasksInvalidLimit(t *testing.T) {
	client, err := weeek.NewClient("test-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, _, err = client.SearchTasks(context.Background(), "q", 0, 0, 0, 0)
	if err == nil {
		t.Error("expected error for limit=0")
	}

	_, _, err = client.SearchTasks(context.Background(), "q", 0, 0, 51, 0)
	if err == nil {
		t.Error("expected error for limit=51")
	}
}

func TestSearchTasksInvalidOffset(t *testing.T) {
	client, err := weeek.NewClient("test-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, _, err = client.SearchTasks(context.Background(), "q", 0, 0, 10, -1)
	if err == nil {
		t.Error("expected error for offset=-1")
	}
}

func TestSearchTasksSuccessFalse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"success":false}`)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	_, _, err := client.SearchTasks(context.Background(), "q", 0, 0, 10, 0)
	if err == nil {
		t.Error("expected error for success=false")
	}
}

func TestSearchTasksHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	_, _, err := client.SearchTasks(context.Background(), "q", 0, 0, 10, 0)
	if err == nil {
		t.Error("expected error for HTTP 500")
	}
}

func TestListUserTasks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/tm/tasks" {
			t.Errorf("expected /tm/tasks, got %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("userId") != "user-123" {
			t.Errorf("expected userId=user-123, got %s", q.Get("userId"))
		}
		if q.Get("completed") != "1" {
			t.Errorf("expected completed=1, got %s", q.Get("completed"))
		}
		if q.Get("projectId") != "5" {
			t.Errorf("expected projectId=5, got %s", q.Get("projectId"))
		}
		if q.Get("boardId") != "9" {
			t.Errorf("expected boardId=9, got %s", q.Get("boardId"))
		}
		if q.Get("perPage") != "10" {
			t.Errorf("expected perPage=10, got %s", q.Get("perPage"))
		}
		if q.Get("offset") != "0" {
			t.Errorf("expected offset=0, got %s", q.Get("offset"))
		}

		resp := weeek.TasksResponse{
			Success: true,
			Tasks: []weeek.Task{
				{ID: 1, Title: "My task"},
			},
			HasMore: false,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	tasks, hasMore, err := client.ListUserTasks(context.Background(), "user-123", 5, 9, 1, 10, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 1 || tasks[0].Title != "My task" {
		t.Errorf("unexpected tasks: %+v", tasks)
	}
	if hasMore {
		t.Error("expected hasMore=false")
	}
}

func TestListUserTasksCompletedZero(t *testing.T) {
	var gotCompleted string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCompleted = r.URL.Query().Get("completed")
		fmt.Fprint(w, `{"success":true,"tasks":[],"hasMore":false}`)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	_, _, err := client.ListUserTasks(context.Background(), "user-123", 0, 0, 0, 10, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotCompleted != "0" {
		t.Errorf("expected completed=0, got %s", gotCompleted)
	}
}

func TestListUserTasksInvalidCompleted(t *testing.T) {
	client, err := weeek.NewClient("test-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, _, err = client.ListUserTasks(context.Background(), "user-123", 0, 0, 2, 10, 0)
	if err == nil {
		t.Error("expected error for completed=2")
	}

	_, _, err = client.ListUserTasks(context.Background(), "user-123", 0, 0, -1, 10, 0)
	if err == nil {
		t.Error("expected error for completed=-1")
	}
}

func TestListUserTasksEmptyUserID(t *testing.T) {
	client, err := weeek.NewClient("test-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, _, err = client.ListUserTasks(context.Background(), "", 0, 0, 0, 10, 0)
	if err == nil {
		t.Error("expected error for empty userID")
	}
}

func TestListUserTasksHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	_, _, err := client.ListUserTasks(context.Background(), "user-123", 0, 0, 0, 10, 0)
	if err == nil {
		t.Error("expected error for HTTP 500")
	}
}

func TestListProjectTasks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/tm/tasks" {
			t.Errorf("expected /tm/tasks, got %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("projectId") != "7" {
			t.Errorf("expected projectId=7, got %s", q.Get("projectId"))
		}
		if q.Get("perPage") != "50" {
			t.Errorf("expected perPage=50, got %s", q.Get("perPage"))
		}
		if q.Get("offset") != "100" {
			t.Errorf("expected offset=100, got %s", q.Get("offset"))
		}

		resp := weeek.TasksResponse{
			Success: true,
			Tasks: []weeek.Task{
				{ID: 1, Title: "Project task"},
			},
			HasMore: true,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	tasks, hasMore, err := client.ListProjectTasks(context.Background(), 7, 50, 100)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if !hasMore {
		t.Error("expected hasMore=true")
	}
}

func TestListProjectTasksInvalidProjectID(t *testing.T) {
	client, err := weeek.NewClient("test-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, _, err = client.ListProjectTasks(context.Background(), 0, 10, 0)
	if err == nil {
		t.Error("expected error for projectID=0")
	}

	_, _, err = client.ListProjectTasks(context.Background(), -1, 10, 0)
	if err == nil {
		t.Error("expected error for projectID=-1")
	}
}

func TestListProjectTasksHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	_, _, err := client.ListProjectTasks(context.Background(), 1, 10, 0)
	if err == nil {
		t.Error("expected error for HTTP 500")
	}
}

func TestMe(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/user/me" {
			t.Errorf("expected /user/me, got %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("missing or invalid Authorization header")
		}

		resp := weeek.UserResponse{
			Success: true,
			User:    weeek.User{ID: "example-uuid"},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	user, err := client.Me(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.ID != "example-uuid" {
		t.Errorf("expected ID=example-uuid, got %s", user.ID)
	}
}

func TestMeSuccessFalse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"success":false}`)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	_, err := client.Me(context.Background())
	if err == nil {
		t.Error("expected error for success=false")
	}
}

func TestMeHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	_, err := client.Me(context.Background())
	if err == nil {
		t.Error("expected error for HTTP 401")
	}
}

func TestGetTaskContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.GetTask(ctx, 1)
	if err == nil {
		t.Error("expected error for cancelled context")
	}
}
