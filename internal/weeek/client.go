package weeek

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	defaultBaseURL  = "https://api.weeek.net/public/v1"
	defaultTimeout  = 15 * time.Second
	maxResponseSize = 4 << 20 // 4 MiB
)

// Client is an HTTP client for the WEEEK Public API.
type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

// NewClient creates a new WEEEK API client.
// The token is used only for the Authorization header and is never logged.
// It returns an error if the token is empty.
func NewClient(token string) (*Client, error) {
	if token == "" {
		return nil, errors.New("token must not be empty")
	}
	return &Client{
		baseURL: defaultBaseURL,
		token:   token,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

// NewLoopbackClient creates a client for local HTTP testing.
func NewLoopbackClient(token, serverURL string) (*Client, error) {
	u, err := url.Parse(serverURL)
	if err != nil {
		return nil, err
	}

	if u.Scheme != "http" ||
		(u.Hostname() != "127.0.0.1" && u.Hostname() != "::1") ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
		u.Path != "" {
		return nil, errors.New("only loopback test URLs are allowed")
	}

	client, err := NewClient(token)
	if err != nil {
		return nil, err
	}

	client.baseURL = serverURL
	client.httpClient.Transport = &http.Transport{}

	return client, nil
}

// ListProjects returns all projects.
func (c *Client) ListProjects(ctx context.Context) ([]Project, error) {
	endpoint := fmt.Sprintf("%s/tm/projects", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	c.setAuthHeader(req)

	var resp ProjectsResponse
	if err := c.do(req, &resp); err != nil {
		return nil, err
	}
	if !resp.Success {
		return nil, errors.New("api returned success=false")
	}
	return resp.Projects, nil
}

// ListBoards returns the boards of the given project.
func (c *Client) ListBoards(ctx context.Context, projectID int) ([]Board, error) {
	if projectID <= 0 {
		return nil, errors.New("projectID must be positive")
	}

	endpoint := fmt.Sprintf("%s/tm/boards?projectId=%d", c.baseURL, projectID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	c.setAuthHeader(req)

	var resp BoardsResponse
	if err := c.do(req, &resp); err != nil {
		return nil, err
	}
	if !resp.Success {
		return nil, errors.New("api returned success=false")
	}
	return resp.Boards, nil
}

// ListColumns returns the columns of the given board.
func (c *Client) ListColumns(ctx context.Context, boardID int) ([]BoardColumn, error) {
	if boardID <= 0 {
		return nil, errors.New("boardID must be positive")
	}

	endpoint := fmt.Sprintf("%s/tm/board-columns?boardId=%d", c.baseURL, boardID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	c.setAuthHeader(req)

	var resp BoardColumnsResponse
	if err := c.do(req, &resp); err != nil {
		return nil, err
	}
	if !resp.Success {
		return nil, errors.New("api returned success=false")
	}
	return resp.BoardColumns, nil
}

// ListTasks returns tasks of the given board with pagination.
// limit must be between 1 and 50, offset must be non-negative.
func (c *Client) ListTasks(ctx context.Context, boardID, limit, offset int) ([]Task, bool, error) {
	if boardID <= 0 {
		return nil, false, errors.New("boardID must be positive")
	}
	if limit < 1 || limit > 50 {
		return nil, false, errors.New("limit must be between 1 and 50")
	}
	if offset < 0 {
		return nil, false, errors.New("offset must be non-negative")
	}

	endpoint := fmt.Sprintf("%s/tm/tasks?boardId=%d&perPage=%d&offset=%d", c.baseURL, boardID, limit, offset)
	return c.getTasks(ctx, endpoint)
}

// GetTask returns the task with the given ID.
func (c *Client) GetTask(ctx context.Context, taskID int) (Task, error) {
	if taskID <= 0 {
		return Task{}, errors.New("taskID must be positive")
	}

	endpoint := fmt.Sprintf("%s/tm/tasks/%d", c.baseURL, taskID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Task{}, fmt.Errorf("create request: %w", err)
	}
	c.setAuthHeader(req)

	var resp struct {
		Success bool `json:"success"`
		Task    Task `json:"task"`
	}
	if err := c.do(req, &resp); err != nil {
		return Task{}, err
	}
	if !resp.Success {
		return Task{}, errors.New("api returned success=false")
	}
	return resp.Task, nil
}

// SearchTasks searches tasks with optional project and board filters.
// query must not be empty, limit must be between 1 and 50, offset must be non-negative.
func (c *Client) SearchTasks(ctx context.Context, query string, projectID, boardID, limit, offset int) ([]Task, bool, error) {
	if query == "" {
		return nil, false, errors.New("query must not be empty")
	}
	if limit < 1 || limit > 50 {
		return nil, false, errors.New("limit must be between 1 and 50")
	}
	if offset < 0 {
		return nil, false, errors.New("offset must be non-negative")
	}

	endpoint := fmt.Sprintf("%s/tm/tasks?search=%s&perPage=%d&offset=%d", c.baseURL, url.QueryEscape(query), limit, offset)
	if projectID > 0 {
		endpoint += fmt.Sprintf("&projectId=%d", projectID)
	}
	if boardID > 0 {
		endpoint += fmt.Sprintf("&boardId=%d", boardID)
	}
	return c.getTasks(ctx, endpoint)
}

// ListUserTasks returns tasks assigned to the given user with pagination.
// completed must be 0 or 1. limit must be between 1 and 50, offset must be non-negative.
func (c *Client) ListUserTasks(ctx context.Context, userID string, projectID, boardID, completed, limit, offset int) ([]Task, bool, error) {
	if completed != 0 && completed != 1 {
		return nil, false, errors.New("completed must be 0 or 1")
	}

	done := completed == 1
	return c.ListUserTasksFiltered(ctx, userID, projectID, boardID, &done, limit, offset)
}

// ListUserTasksFiltered supports an optional completion filter.
func (c *Client) ListUserTasksFiltered(ctx context.Context, userID string, projectID, boardID int, completed *bool, limit, offset int) ([]Task, bool, error) {
	if userID == "" {
		return nil, false, errors.New("userID must not be empty")
	}
	if limit < 1 || limit > 50 {
		return nil, false, errors.New("limit must be between 1 and 50")
	}
	if offset < 0 {
		return nil, false, errors.New("offset must be non-negative")
	}

	endpoint := fmt.Sprintf("%s/tm/tasks?userId=%s&perPage=%d&offset=%d", c.baseURL, url.QueryEscape(userID), limit, offset)
	if completed != nil {
		if *completed {
			endpoint += "&completed=1"
		} else {
			endpoint += "&completed=0"
		}
	}
	if projectID > 0 {
		endpoint += fmt.Sprintf("&projectId=%d", projectID)
	}
	if boardID > 0 {
		endpoint += fmt.Sprintf("&boardId=%d", boardID)
	}
	return c.getTasks(ctx, endpoint)
}

// ListProjectTasks returns tasks of the given project with pagination.
// limit must be between 1 and 50, offset must be non-negative.
func (c *Client) ListProjectTasks(ctx context.Context, projectID, limit, offset int) ([]Task, bool, error) {
	if projectID <= 0 {
		return nil, false, errors.New("projectID must be positive")
	}
	if limit < 1 || limit > 50 {
		return nil, false, errors.New("limit must be between 1 and 50")
	}
	if offset < 0 {
		return nil, false, errors.New("offset must be non-negative")
	}

	endpoint := fmt.Sprintf("%s/tm/tasks?projectId=%d&perPage=%d&offset=%d", c.baseURL, projectID, limit, offset)
	return c.getTasks(ctx, endpoint)
}

// Me returns the current user.
func (c *Client) Me(ctx context.Context) (User, error) {
	endpoint := fmt.Sprintf("%s/user/me", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return User{}, fmt.Errorf("create request: %w", err)
	}
	c.setAuthHeader(req)

	var resp UserResponse
	if err := c.do(req, &resp); err != nil {
		return User{}, err
	}
	if !resp.Success {
		return User{}, errors.New("api returned success=false")
	}
	return resp.User, nil
}

// getTasks performs a GET request to a tasks endpoint and decodes the response.
func (c *Client) getTasks(ctx context.Context, endpoint string) ([]Task, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, false, fmt.Errorf("create request: %w", err)
	}
	c.setAuthHeader(req)

	var resp TasksResponse
	if err := c.do(req, &resp); err != nil {
		return nil, false, err
	}
	if !resp.Success {
		return nil, false, errors.New("api returned success=false")
	}
	return resp.Tasks, resp.HasMore, nil
}

func (c *Client) setAuthHeader(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+c.token)
}

func (c *Client) do(req *http.Request, out any) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		// The URL in a transport error can contain search text or a user ID.
		if requestErr, ok := err.(*url.Error); ok {
			err = requestErr.Err
		}
		return fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize+1))
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if len(body) > maxResponseSize {
		return errors.New("response too large")
	}

	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}
