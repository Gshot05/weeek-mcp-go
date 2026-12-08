package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"weeek-mcp/internal/weeek"
)

// newMockServer creates a test HTTP server that routes requests by path.
func newMockServer(t *testing.T, handlers map[string]func(w http.ResponseWriter, r *http.Request)) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler, ok := handlers[r.URL.Path]
		if !ok {
			t.Errorf("unexpected request path: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		handler(w, r)
	}))
}

// writeJSON writes a JSON response with the given value.
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		panic(err)
	}
}

func newTestClient(t *testing.T, serverURL string) *weeek.Client {
	t.Helper()

	client, err := weeek.NewLoopbackClient("test-token", serverURL)
	if err != nil {
		t.Fatalf("NewLoopbackClient: %v", err)
	}

	return client
}

func TestStripHTML(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain text", "hello world", "hello world"},
		{"tags are removed", "<p>Hello <b>world</b></p>", "Hello world"},
		{"entities are decoded", "a &amp; b &lt;c&gt;", "a & b <c>"},
		{"whitespace is collapsed", "  a\n\tb  ", "a b"},
		{"empty string", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stripHTML(tt.in); got != tt.want {
				t.Errorf("stripHTML(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestTruncateRunes(t *testing.T) {
	t.Run("shorter than limit", func(t *testing.T) {
		got, truncated := truncateRunes("abc", 5)
		if got != "abc" || truncated {
			t.Errorf("got (%q, %v), want (%q, false)", got, truncated, "abc")
		}
	})

	t.Run("exactly at limit", func(t *testing.T) {
		got, truncated := truncateRunes("abcde", 5)
		if got != "abcde" || truncated {
			t.Errorf("got (%q, %v), want (%q, false)", got, truncated, "abcde")
		}
	})

	t.Run("longer than limit", func(t *testing.T) {
		got, truncated := truncateRunes("abcdef", 3)
		if got != "abc" || !truncated {
			t.Errorf("got (%q, %v), want (%q, true)", got, truncated, "abc")
		}
	})

	t.Run("multibyte runes are not split", func(t *testing.T) {
		got, truncated := truncateRunes("привет", 3)
		if got != "при" || !truncated {
			t.Errorf("got (%q, %v), want (%q, true)", got, truncated, "при")
		}
		if utf8.RuneCountInString(got) != 3 {
			t.Errorf("expected 3 runes, got %d", utf8.RuneCountInString(got))
		}
	})
}

func TestCompletionPercent(t *testing.T) {
	tests := []struct {
		completed, total int
		want             float64
	}{
		{0, 0, 0},
		{0, 10, 0},
		{5, 10, 50},
		{1, 3, 100.0 / 3.0},
		{10, 10, 100},
	}
	for _, tt := range tests {
		if got := completionPercent(tt.completed, tt.total); math.IsNaN(got) || math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("completionPercent(%d, %d) = %v, want %v", tt.completed, tt.total, got, tt.want)
		}
	}
}

func TestColumnNamesMap(t *testing.T) {
	columns := []weeek.BoardColumn{
		{ID: 1, Name: "To Do"},
		{ID: 2, Name: "Done"},
	}
	got := columnNamesMap(columns)
	if len(got) != 2 || got[1] != "To Do" || got[2] != "Done" {
		t.Errorf("unexpected map: %v", got)
	}
}

func TestLocationsForTask(t *testing.T) {
	columnNames := map[int]string{
		1: "To Do",
		2: "In Progress",
	}

	t.Run("filters by board and maps column names", func(t *testing.T) {
		task := weeek.Task{
			ID: 1,
			Locations: []weeek.TaskLocation{
				{ProjectID: intPtr(7), BoardID: intPtr(10), BoardColumnID: intPtr(2)},
				{ProjectID: intPtr(7), BoardID: intPtr(20), BoardColumnID: intPtr(1)},
				{ProjectID: intPtr(7), BoardID: intPtr(10), BoardColumnID: intPtr(1)},
			},
		}
		got := locationsForTask(task, 10, columnNames)
		if len(got) != 2 {
			t.Fatalf("expected 2 locations, got %d", len(got))
		}
		if got[0].ColumnID == nil || *got[0].ColumnID != 2 || got[0].Column != "In Progress" {
			t.Errorf("unexpected first location: %+v", got[0])
		}
		if got[0].ProjectID == nil || *got[0].ProjectID != 7 {
			t.Errorf("unexpected project ID: %+v", got[0])
		}
		if got[1].ColumnID == nil || *got[1].ColumnID != 1 || got[1].Column != "To Do" {
			t.Errorf("unexpected second location: %+v", got[1])
		}
	})

	t.Run("unknown column gets empty name", func(t *testing.T) {
		task := weeek.Task{
			ID: 1,
			Locations: []weeek.TaskLocation{
				{BoardID: intPtr(10), BoardColumnID: intPtr(99)},
			},
		}
		got := locationsForTask(task, 10, columnNames)
		if len(got) != 1 || got[0].Column != "" {
			t.Errorf("expected one location with empty column, got %+v", got)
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
		got := locationsForTask(task, 10, columnNames)
		if len(got) != 1 {
			t.Errorf("expected 1 location, got %d", len(got))
		}
	})

	t.Run("nil board or column IDs are skipped", func(t *testing.T) {
		task := weeek.Task{
			ID: 1,
			Locations: []weeek.TaskLocation{
				{BoardID: nil, BoardColumnID: intPtr(1)},
				{BoardID: intPtr(10), BoardColumnID: nil},
			},
		}
		got := locationsForTask(task, 10, columnNames)
		if len(got) != 0 {
			t.Errorf("expected 0 locations, got %d", len(got))
		}
	})
}

func TestToCompactTask(t *testing.T) {
	dueDate := "2026-12-31"
	columnNames := map[int]string{1: "To Do"}
	task := weeek.Task{
		ID:          100,
		Title:       "Task A",
		IsCompleted: true,
		Priority:    2,
		DueDate:     &dueDate,
		Locations: []weeek.TaskLocation{
			{BoardID: intPtr(10), BoardColumnID: intPtr(1)},
		},
	}

	got := toCompactTask(task, 10, columnNames)
	if got.ID != 100 || got.Title != "Task A" || !got.IsCompleted || got.Priority != 2 {
		t.Errorf("unexpected compact task: %+v", got)
	}
	if got.DueDate == nil || *got.DueDate != dueDate {
		t.Errorf("unexpected due date: %v", got.DueDate)
	}
	if got.DueDateTime != nil {
		t.Errorf("expected nil due date time, got %v", got.DueDateTime)
	}
	if len(got.Locations) != 1 || got.Locations[0].Column != "To Do" {
		t.Errorf("unexpected locations: %+v", got.Locations)
	}
}

func TestCountBoardTasks(t *testing.T) {
	columnNames := map[int]string{1: "To Do", 2: "In Progress", 3: "Empty"}
	tasks := []weeek.Task{
		{
			ID:          1,
			IsCompleted: false,
			Locations: []weeek.TaskLocation{
				{BoardID: intPtr(10), BoardColumnID: intPtr(1)},
			},
		},
		{
			ID:          2,
			IsCompleted: true,
			Locations: []weeek.TaskLocation{
				{BoardID: intPtr(10), BoardColumnID: intPtr(2)},
				{BoardID: intPtr(10), BoardColumnID: intPtr(1)},
			},
		},
		{
			ID:          3,
			IsCompleted: true,
			Locations: []weeek.TaskLocation{
				{BoardID: intPtr(20), BoardColumnID: intPtr(1)},
			},
		},
		{
			ID:          4,
			IsCompleted: false,
			Locations: []weeek.TaskLocation{
				{BoardID: intPtr(10), BoardColumnID: nil},
			},
		},
		{
			ID:          5,
			IsCompleted: false,
			Locations: []weeek.TaskLocation{
				{BoardID: intPtr(10), BoardColumnID: intPtr(99)},
			},
		},
		{
			ID:          1,
			IsCompleted: false,
			Locations: []weeek.TaskLocation{
				{BoardID: intPtr(10), BoardColumnID: intPtr(1)},
			},
		},
	}

	got := countBoardTasks(tasks, 10, columnNames)
	if got.BoardID != 10 {
		t.Errorf("expected board ID 10, got %d", got.BoardID)
	}
	if got.TotalTasks != 4 {
		t.Errorf("expected 4 unique tasks, got %d", got.TotalTasks)
	}
	if got.Completed != 1 || got.NotCompleted != 3 {
		t.Errorf("expected 1 completed and 3 not completed, got %d/%d", got.Completed, got.NotCompleted)
	}
	if got.NoColumnTasks != 1 {
		t.Errorf("expected 1 task without a column, got %d", got.NoColumnTasks)
	}

	counts := map[int]int{}
	for _, c := range got.Columns {
		counts[c.ColumnID] = c.Count
	}
	if counts[1] != 2 || counts[2] != 1 || counts[3] != 0 || counts[99] != 1 {
		t.Errorf("unexpected column counts: %+v", got.Columns)
	}
	// Columns are sorted by ID.
	for i := 1; i < len(got.Columns); i++ {
		if got.Columns[i].ColumnID < got.Columns[i-1].ColumnID {
			t.Errorf("columns are not sorted by ID: %+v", got.Columns)
			break
		}
	}
}

func TestFetchAllTasks(t *testing.T) {
	t.Run("deduplicates tasks across pages", func(t *testing.T) {
		pages := [][]weeek.Task{
			{{ID: 1}, {ID: 2}},
			{{ID: 2}, {ID: 3}},
		}
		calls := 0
		fetch := func(offset int) ([]weeek.Task, bool, error) {
			calls++
			return pages[calls-1], calls < len(pages), nil
		}

		tasks, partial, err := fetchAllTasks(context.Background(), fetch)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if partial {
			t.Error("expected partial=false")
		}
		if len(tasks) != 3 {
			t.Fatalf("expected 3 unique tasks, got %d", len(tasks))
		}
		if tasks[0].ID != 1 || tasks[1].ID != 2 || tasks[2].ID != 3 {
			t.Errorf("unexpected tasks: %+v", tasks)
		}
	})

	t.Run("stops at maxAutoPages", func(t *testing.T) {
		calls := 0
		fetch := func(offset int) ([]weeek.Task, bool, error) {
			calls++
			return []weeek.Task{{ID: calls}}, true, nil
		}

		tasks, partial, err := fetchAllTasks(context.Background(), fetch)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if calls != maxAutoPages {
			t.Errorf("expected %d calls, got %d", maxAutoPages, calls)
		}
		if len(tasks) != maxAutoPages {
			t.Errorf("expected %d tasks, got %d", maxAutoPages, len(tasks))
		}
		if !partial {
			t.Error("expected partial=true when the page limit is reached")
		}
	})

	t.Run("stops when a page makes no progress", func(t *testing.T) {
		calls := 0
		fetch := func(offset int) ([]weeek.Task, bool, error) {
			calls++
			if calls == 1 {
				return []weeek.Task{{ID: 1}}, true, nil
			}
			// The same task again: no new tasks.
			return []weeek.Task{{ID: 1}}, true, nil
		}

		tasks, partial, err := fetchAllTasks(context.Background(), fetch)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if calls != 2 {
			t.Errorf("expected 2 calls, got %d", calls)
		}
		if len(tasks) != 1 {
			t.Errorf("expected 1 task, got %d", len(tasks))
		}
		if !partial {
			t.Error("expected partial=true when there is no progress")
		}
	})

	t.Run("propagates fetch error", func(t *testing.T) {
		fetch := func(offset int) ([]weeek.Task, bool, error) {
			return nil, false, errors.New("boom")
		}

		_, _, err := fetchAllTasks(context.Background(), fetch)
		if err == nil || err.Error() != "boom" {
			t.Errorf("expected error boom, got %v", err)
		}
	})

	t.Run("propagates context cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		fetch := func(offset int) ([]weeek.Task, bool, error) {
			t.Error("fetch must not be called with a cancelled context")
			return nil, false, nil
		}

		_, _, err := fetchAllTasks(ctx, fetch)
		if err == nil {
			t.Error("expected error for cancelled context")
		}
	})
}

func TestValidateLimitOffset(t *testing.T) {
	if err := validateLimitOffset(1, 0); err != nil {
		t.Errorf("expected no error for limit=1, offset=0, got %v", err)
	}
	if err := validateLimitOffset(50, 100); err != nil {
		t.Errorf("expected no error for limit=50, offset=100, got %v", err)
	}
	if err := validateLimitOffset(0, 0); err == nil {
		t.Error("expected error for limit=0")
	}
	if err := validateLimitOffset(51, 0); err == nil {
		t.Error("expected error for limit=51")
	}
	if err := validateLimitOffset(10, -1); err == nil {
		t.Error("expected error for offset=-1")
	}
}

func TestSortColumnCounts(t *testing.T) {
	columns := []columnCount{
		{ColumnID: 3},
		{ColumnID: 1},
		{ColumnID: 2},
	}
	sortColumnCounts(columns)
	for i, want := range []int{1, 2, 3} {
		if columns[i].ColumnID != want {
			t.Fatalf("expected sorted IDs [1 2 3], got %+v", columns)
		}
	}
}

func TestFetchAllPagesForBoard(t *testing.T) {
	server := newMockServer(t, map[string]func(w http.ResponseWriter, r *http.Request){
		"/tm/tasks": func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("boardId") != "10" {
				t.Errorf("expected boardId=10, got %s", q.Get("boardId"))
			}
			if q.Get("perPage") != fmt.Sprint(pageLimit) {
				t.Errorf("expected perPage=%d, got %s", pageLimit, q.Get("perPage"))
			}
			offset := 0
			fmt.Sscanf(q.Get("offset"), "%d", &offset)
			switch offset {
			case 0:
				writeJSON(w, weeek.TasksResponse{
					Success: true,
					Tasks:   []weeek.Task{{ID: 1}, {ID: 2}},
					HasMore: true,
				})
			case pageLimit:
				writeJSON(w, weeek.TasksResponse{
					Success: true,
					Tasks:   []weeek.Task{{ID: 3}},
					HasMore: false,
				})
			default:
				t.Errorf("unexpected offset: %s", q.Get("offset"))
			}
		},
	})
	defer server.Close()

	tasks, partial, err := fetchAllPagesForBoard(context.Background(), newTestClient(t, server.URL), 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if partial {
		t.Error("expected partial=false")
	}
	if len(tasks) != 3 {
		t.Errorf("expected 3 tasks, got %d", len(tasks))
	}
}

func TestFetchAllPagesForProject(t *testing.T) {
	server := newMockServer(t, map[string]func(w http.ResponseWriter, r *http.Request){
		"/tm/tasks": func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("projectId") != "7" {
				t.Errorf("expected projectId=7, got %s", q.Get("projectId"))
			}
			offset := 0
			fmt.Sscanf(q.Get("offset"), "%d", &offset)
			switch offset {
			case 0:
				writeJSON(w, weeek.TasksResponse{
					Success: true,
					Tasks:   []weeek.Task{{ID: 1}},
					HasMore: true,
				})
			case pageLimit:
				writeJSON(w, weeek.TasksResponse{
					Success: true,
					Tasks:   []weeek.Task{{ID: 2}},
					HasMore: false,
				})
			default:
				t.Errorf("unexpected offset: %s", q.Get("offset"))
			}
		},
	})
	defer server.Close()

	tasks, partial, err := fetchAllPagesForProject(context.Background(), newTestClient(t, server.URL), 7)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if partial {
		t.Error("expected partial=false")
	}
	if len(tasks) != 2 {
		t.Errorf("expected 2 tasks, got %d", len(tasks))
	}
}

func TestFetchColumns(t *testing.T) {
	server := newMockServer(t, map[string]func(w http.ResponseWriter, r *http.Request){
		"/tm/board-columns": func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("boardId") != "10" {
				t.Errorf("expected boardId=10, got %s", r.URL.Query().Get("boardId"))
			}
			writeJSON(w, weeek.BoardColumnsResponse{
				Success: true,
				BoardColumns: []weeek.BoardColumn{
					{ID: 1, Name: "To Do"},
					{ID: 2, Name: "Done"},
				},
			})
		},
	})
	defer server.Close()

	names, err := fetchColumns(context.Background(), newTestClient(t, server.URL), 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(names) != 2 || names[1] != "To Do" || names[2] != "Done" {
		t.Errorf("unexpected column names: %v", names)
	}
}

func TestFetchColumnsError(t *testing.T) {
	server := newMockServer(t, map[string]func(w http.ResponseWriter, r *http.Request){
		"/tm/board-columns": func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		},
	})
	defer server.Close()

	_, err := fetchColumns(context.Background(), newTestClient(t, server.URL), 10)
	if err == nil {
		t.Fatal("expected error for HTTP 500")
	}
	if !strings.Contains(err.Error(), "list columns") {
		t.Errorf("expected wrapped error, got %v", err)
	}
}
