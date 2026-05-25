package turboapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultBaseURL    = "https://api.turboapi.ai/api/v1"
	defaultTimeout    = 30 * time.Second
	defaultPollInt    = 2 * time.Second
	defaultPollTimout = 300 * time.Second
)

// ClientOption allows configuring the SDK client.
type ClientOption func(*Client)

// WithBaseURL overrides the default API base URL.
func WithBaseURL(baseURL string) ClientOption {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(baseURL, "/")
	}
}

// WithTimeout overrides the default HTTP request timeout.
func WithTimeout(d time.Duration) ClientOption {
	return func(c *Client) {
		c.httpClient.Timeout = d
	}
}

// WithHTTPClient allows providing a custom *http.Client.
func WithHTTPClient(hc *http.Client) ClientOption {
	return func(c *Client) {
		c.httpClient = hc
	}
}

// Client is the TurboAPI SDK client.
// Create one via NewClient, then use .Call, .Tasks, and .Apis to interact with the API.
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client

	Apis  *ApisModule
	Call  *CallModule
	Tasks *TasksModule
}

// NewClient creates a new TurboAPI client.
//
//	client := turboapi.NewClient("tbp_xxxxx")
//	task, err := client.Call.CreateAndWait(ctx, "karaoke-maker", input, nil)
func NewClient(apiKey string, opts ...ClientOption) *Client {
	c := &Client{
		baseURL:    defaultBaseURL,
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: defaultTimeout},
	}
	for _, opt := range opts {
		opt(c)
	}
	c.Apis = &ApisModule{client: c}
	c.Call = &CallModule{client: c}
	c.Tasks = &TasksModule{client: c}
	return c
}

// doRequest performs an HTTP request and decodes the success data.
func (c *Client) doRequest(method, path string, body, result interface{}, query url.Values) error {
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, u, reqBody)
	if err != nil {
		return &NetworkError{TurboAPIError{Message: fmt.Sprintf("create request: %v", err), ErrorCode: "NETWORK_ERROR"}}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return &NetworkError{TurboAPIError{Message: fmt.Sprintf("request failed: %v", err), ErrorCode: "NETWORK_ERROR"}}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return &NetworkError{TurboAPIError{Message: fmt.Sprintf("read response: %v", err), ErrorCode: "NETWORK_ERROR"}}
	}

	var apiResp apiResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}

	if !apiResp.Success {
		errResp := responseError{Code: "UNKNOWN", Message: "Unknown error"}
		if apiResp.Error != nil {
			errResp = *apiResp.Error
		}
		return fromAPIError(resp.StatusCode, errResp, apiResp.Meta)
	}

	if result != nil && apiResp.Data != nil {
		if err := json.Unmarshal(apiResp.Data, result); err != nil {
			return fmt.Errorf("decode data: %w", err)
		}
	}
	return nil
}

// TaskResponseFromReader is a helper used internally by Call/Tasks modules.

// --- Apis Module ---

// ApisModule provides methods for discovering and browsing the API marketplace.
type ApisModule struct{ client *Client }

// ListAPIOptions are filters for listing APIs.
type ListAPIOptions struct {
	Page      int
	PageSize  int
	Category  string
	Tags      []string
	Search    string
	SortBy    string
	SortOrder string
}

// List returns a paginated list of available APIs in the marketplace.
func (m *ApisModule) List(opts *ListAPIOptions) (*APIListResponse, error) {
	q := url.Values{}
	page, pageSize := 1, 20
	sortBy, sortOrder := "created_at", "desc"
	if opts != nil {
		page = max(opts.Page, 1)
		pageSize = clamp(opts.PageSize, 1, 100)
		if opts.Category != "" {
			q.Set("category", opts.Category)
		}
		if len(opts.Tags) > 0 {
			q.Set("tags", strings.Join(opts.Tags, ","))
		}
		if opts.Search != "" {
			q.Set("search", opts.Search)
		}
		if opts.SortBy != "" {
			sortBy = opts.SortBy
		}
		if opts.SortOrder != "" {
			sortOrder = opts.SortOrder
		}
	}
	q.Set("page", fmt.Sprintf("%d", page))
	q.Set("page_size", fmt.Sprintf("%d", pageSize))
	q.Set("sort_by", sortBy)
	q.Set("sort_order", sortOrder)

	var list APIListResponse
	err := m.client.doRequest(http.MethodGet, "/apis", nil, &list, q)
	if err != nil {
		return nil, err
	}
	return &list, nil
}

// Get retrieves detail for a specific API by its slug.
func (m *ApisModule) Get(slug string) (*APIResponse, error) {
	var api APIResponse
	err := m.client.doRequest(http.MethodGet, "/apis/"+slug, nil, &api, nil)
	if err != nil {
		return nil, err
	}
	return &api, nil
}

// Categories returns a paginated list of API categories.
func (m *ApisModule) Categories(opts *ListAPIOptions) (*CategoriesListResponse, error) {
	q := url.Values{}
	page, pageSize := 1, 20
	if opts != nil {
		page = max(opts.Page, 1)
		pageSize = clamp(opts.PageSize, 1, 100)
	}
	q.Set("page", fmt.Sprintf("%d", page))
	q.Set("page_size", fmt.Sprintf("%d", pageSize))

	var list CategoriesListResponse
	err := m.client.doRequest(http.MethodGet, "/apis/categories", nil, &list, q)
	if err != nil {
		return nil, err
	}
	return &list, nil
}

// --- Call Module ---

// CallModule provides methods for creating and managing task executions.
type CallModule struct{ client *Client }

// Create submits a new task for execution.
func (m *CallModule) Create(slugID string, input map[string]interface{}) (*TaskResponse, error) {
	var task TaskResponse
	err := m.client.doRequest(
		http.MethodPost, "/call",
		taskRequest{SlugID: slugID, Input: input},
		&task, nil,
	)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// Get retrieves the current status and details of a task.
func (m *CallModule) Get(taskID string) (*TaskResponse, error) {
	var task TaskResponse
	err := m.client.doRequest(http.MethodGet, "/call/"+taskID, nil, &task, nil)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// Cancel requests cancellation of a queued task.
func (m *CallModule) Cancel(taskID string) error {
	return m.client.doRequest(http.MethodPost, "/call/"+taskID+"/cancel", nil, nil, nil)
}

// CreateAndWaitOptions controls the polling behaviour of CreateAndWait.
type CreateAndWaitOptions struct {
	Timeout      time.Duration
	PollInterval time.Duration
}

// CreateAndWait submits a task and blocks until it reaches a terminal state.
func (m *CallModule) CreateAndWait(
	slugID string,
	input map[string]interface{},
	opts *CreateAndWaitOptions,
) (*TaskResponse, error) {
	timeout := defaultPollTimout
	pollInt := defaultPollInt
	if opts != nil {
		if opts.Timeout > 0 {
			timeout = opts.Timeout
		}
		if opts.PollInterval > 0 {
			pollInt = opts.PollInterval
		}
	}

	task, err := m.Create(slugID, input)
	if err != nil {
		return nil, err
	}

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		task, err = m.Get(task.TaskID)
		if err != nil {
			return nil, err
		}
		if task.Status.IsTerminal() {
			return task, nil
		}
		remaining := time.Until(deadline)
		sleep := pollInt
		if remaining < sleep {
			sleep = remaining
		}
		if sleep <= 0 {
			break
		}
		time.Sleep(sleep)
	}

	return task, &TimeoutError{TurboAPIError{
		Message:   fmt.Sprintf("task %s did not complete within %v", task.TaskID, timeout),
		ErrorCode: "TIMEOUT",
		Details: map[string]interface{}{
			"task_id":     task.TaskID,
			"last_status": string(task.Status),
		},
	}}
}

// --- Tasks Module ---

// TasksModule provides methods for listing and querying tasks.
type TasksModule struct{ client *Client }

// ListOptions are filters for listing tasks.
type ListOptions struct {
	Status   TaskStatus
	APISlug  string
	Page     int
	PageSize int
}

// List returns a paginated list of tasks for the authenticated user.
func (m *TasksModule) List(opts *ListOptions) (*TaskListResponse, error) {
	q := url.Values{}
	page, pageSize := 1, 20
	if opts != nil {
		page = max(opts.Page, 1)
		pageSize = clamp(opts.PageSize, 1, 100)
		if opts.Status != "" {
			q.Set("status", string(opts.Status))
		}
		if opts.APISlug != "" {
			q.Set("api_slug", opts.APISlug)
		}
	}
	q.Set("page", fmt.Sprintf("%d", page))
	q.Set("page_size", fmt.Sprintf("%d", pageSize))

	var list TaskListResponse
	err := m.client.doRequest(http.MethodGet, "/tasks", nil, &list, q)
	if err != nil {
		return nil, err
	}
	return &list, nil
}

// Get retrieves a specific task's full detail.
func (m *TasksModule) Get(taskID string) (*TaskResponse, error) {
	var task TaskResponse
	err := m.client.doRequest(http.MethodGet, "/tasks/"+taskID, nil, &task, nil)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// LogsOptions controls pagination for task logs.
type LogsOptions struct {
	Page     int
	PageSize int
}

// Logs retrieves execution logs for a task.
func (m *TasksModule) Logs(taskID string, opts *LogsOptions) (map[string]interface{}, error) {
	q := url.Values{}
	page, pageSize := 1, 50
	if opts != nil {
		page = max(opts.Page, 1)
		pageSize = clamp(opts.PageSize, 1, 100)
	}
	q.Set("page", fmt.Sprintf("%d", page))
	q.Set("page_size", fmt.Sprintf("%d", pageSize))

	var result map[string]interface{}
	err := m.client.doRequest(http.MethodGet, "/tasks/"+taskID+"/logs", nil, &result, q)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
