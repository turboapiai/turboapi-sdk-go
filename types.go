package turboapi

import (
	"encoding/json"
	"time"
)

// TaskStatus represents the current state of a task.
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusQueued     TaskStatus = "queued"
	TaskStatusStarting   TaskStatus = "starting"
	TaskStatusProcessing TaskStatus = "processing"
	TaskStatusSucceeded  TaskStatus = "succeeded"
	TaskStatusFailed     TaskStatus = "failed"
	TaskStatusCancelled  TaskStatus = "cancelled"
	TaskStatusTimeout    TaskStatus = "timeout"
)

// IsTerminal returns true if the status is a final state.
func (s TaskStatus) IsTerminal() bool {
	switch s {
	case TaskStatusSucceeded, TaskStatusFailed, TaskStatusCancelled, TaskStatusTimeout:
		return true
	default:
		return false
	}
}

// IsActive returns true if the task is still being processed.
func (s TaskStatus) IsActive() bool {
	switch s {
	case TaskStatusQueued, TaskStatusStarting, TaskStatusProcessing:
		return true
	default:
		return false
	}
}

// TaskPriority represents the execution priority of a task.
type TaskPriority string

const (
	TaskPriorityLow     TaskPriority = "low"
	TaskPriorityNormal  TaskPriority = "normal"
	TaskPriorityHigh    TaskPriority = "high"
	TaskPriorityCritical TaskPriority = "critical"
)

// TaskLogItem is a single log entry for a task execution.
type TaskLogItem struct {
	Timestamp string                 `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

// TaskResponse is the full response returned for a task.
type TaskResponse struct {
	ID             string                 `json:"id"`
	TaskID         string                 `json:"task_id"`
	Name           string                 `json:"name"`
	Status         TaskStatus             `json:"status,omitempty"`
	Progress       int                    `json:"progress"`
	TotalItems     int                    `json:"total_items"`
	CompletedItems int                    `json:"completed_items"`
	FailedItems    int                    `json:"failed_items"`
	Message        *string                `json:"message,omitempty"`
	ErrorMessage   *string                `json:"error_message,omitempty"`
	Output         interface{}            `json:"output,omitempty"`
	APISlug        *string                `json:"api_slug,omitempty"`
	Priority       *string                `json:"priority,omitempty"`
	PredictionID   *string                `json:"prediction_id,omitempty"`
	RetryCount     int                    `json:"retry_count"`
	MaxRetries     int                    `json:"max_retries"`
	Logs           []TaskLogItem          `json:"logs,omitempty"`
	CreatedAt      *time.Time             `json:"created_at,omitempty"`
	StartedAt      *time.Time             `json:"started_at,omitempty"`
	CompletedAt    *time.Time             `json:"completed_at,omitempty"`
	ExpiresAt      *time.Time             `json:"expires_at,omitempty"`
}

// PaginationMeta holds pagination information from list responses.
type PaginationMeta struct {
	Total      int `json:"total"`
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalPages int `json:"total_pages"`
}

// TaskListResponse is a paginated list of tasks.
type TaskListResponse struct {
	Items      []TaskResponse `json:"items"`
	Pagination PaginationMeta `json:"pagination"`
}

// taskRequest is the JSON body for creating a task.
type taskRequest struct {
	SlugID string                 `json:"slug_id"`
	Input  map[string]interface{} `json:"input"`
}

// apiResponse wraps the outer TurboAPI response envelope.
type apiResponse struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Meta    *responseMeta   `json:"meta,omitempty"`
	Error   *responseError  `json:"error,omitempty"`
}

// APIResponse is a public API listing returned from the marketplace.
type APIResponse struct {
	ID                 string                 `json:"id"`
	Name               string                 `json:"name"`
	Slug               string                 `json:"slug"`
	Description        *string                `json:"description,omitempty"`
	CategoryID         *int                   `json:"category_id,omitempty"`
	Endpoint           *string                `json:"endpoint,omitempty"`
	Method             *string                `json:"method,omitempty"`
	Documentation      map[string]interface{} `json:"documentation,omitempty"`
	Pricing            map[string]interface{} `json:"pricing,omitempty"`
	Status             string                 `json:"status"`
	IsOfficial         bool                   `json:"is_official"`
	APIType            *string                `json:"api_type,omitempty"`
	HandlerName        *string                `json:"handler_name,omitempty"`
	UpstreamPlatformID *string                `json:"upstream_platform_id,omitempty"`
	Parameters         map[string]interface{} `json:"parameters,omitempty"`
	Tags               []string               `json:"tags,omitempty"`
	ConfigJSON         map[string]interface{} `json:"config_json,omitempty"`
	ShowDetail         bool                   `json:"show_detail"`
	CreatedAt          *string                `json:"created_at,omitempty"`
	UpdatedAt          *string                `json:"updated_at,omitempty"`
}

// CategoryResponse is an API category item.
type CategoryResponse struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description *string `json:"description,omitempty"`
	IconURL     *string `json:"icon_url,omitempty"`
	SortOrder   int     `json:"sort_order"`
	CreatedAt   *string `json:"created_at,omitempty"`
}

// APIListResponse is a paginated list of public APIs.
type APIListResponse struct {
	Items      []APIResponse  `json:"items"`
	Pagination PaginationMeta `json:"pagination"`
}

// CategoriesListResponse is a paginated list of categories.
type CategoriesListResponse struct {
	Items      []CategoryResponse `json:"items"`
	Pagination PaginationMeta     `json:"pagination"`
}

type responseMeta struct {
	RequestID string `json:"request_id"`
	Timestamp string `json:"timestamp"`
	Message   string `json:"message,omitempty"`
}

type responseError struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}
