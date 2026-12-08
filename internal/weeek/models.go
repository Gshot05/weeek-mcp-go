package weeek

// BoardColumn represents a column on a WEEEK board.
type BoardColumn struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	BoardID int    `json:"boardId"`
}

// TaskLocation represents a location of a task on a board.
type TaskLocation struct {
	ProjectID     *int `json:"projectId"`
	BoardID       *int `json:"boardId"`
	BoardColumnID *int `json:"boardColumnId"`
}

// Task represents a task on a WEEEK board.
type Task struct {
	ID            int            `json:"id"`
	Title         string         `json:"title"`
	Description   string         `json:"description"`
	Priority      int            `json:"priority"`
	DueDate       *string        `json:"dueDate"`
	DueDateTime   *string        `json:"dueDateTime"`
	ParentID      *int           `json:"parentId"`
	Assignees     []string       `json:"assignees"`
	UserID        string         `json:"userId"`
	AuthorID      string         `json:"authorId"`
	ProjectID     *int           `json:"projectId"`
	BoardID       *int           `json:"boardId"`
	BoardColumnID *int           `json:"boardColumnId"`
	IsCompleted   bool           `json:"isCompleted"`
	Locations     []TaskLocation `json:"locations"`
}

// Project represents a WEEEK project.
type Project struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Board represents a WEEEK board.
type Board struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	ProjectID int    `json:"projectId"`
}

// ProjectsResponse is the response of the projects endpoint.
type ProjectsResponse struct {
	Success  bool      `json:"success"`
	Projects []Project `json:"projects"`
}

// BoardsResponse is the response of the boards endpoint.
type BoardsResponse struct {
	Success bool    `json:"success"`
	Boards  []Board `json:"boards"`
}

// BoardColumnsResponse is the response of the board columns endpoint.
type BoardColumnsResponse struct {
	Success      bool          `json:"success"`
	BoardColumns []BoardColumn `json:"boardColumns"`
}

// TasksResponse is the response of the tasks endpoint.
type TasksResponse struct {
	Success bool   `json:"success"`
	Tasks   []Task `json:"tasks"`
	HasMore bool   `json:"hasMore"`
}

// User represents a WEEEK user.
type User struct {
	ID string `json:"id"`
}

// UserResponse is the response of the user endpoint.
type UserResponse struct {
	Success bool `json:"success"`
	User    User `json:"user"`
}
