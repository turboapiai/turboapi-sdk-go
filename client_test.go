package turboapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func setupTestServer(t *testing.T, handler http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	client := NewClient("test-key",
		WithBaseURL(srv.URL),
		WithTimeout(5*time.Second),
	)
	return client, srv
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func TestCallCreate(t *testing.T) {
	client, srv := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/call" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		writeJSON(w, http.StatusOK, apiResponse{
			Success: true,
			Data: mustJSON(t, TaskResponse{
				TaskID: "task-001",
				Name:   "karaoke-maker",
				Status: TaskStatusQueued,
			}),
		})
	})
	defer srv.Close()

	task, err := client.Call.Create("karaoke-maker", map[string]interface{}{"k": "v"})
	if err != nil {
		t.Fatal(err)
	}
	if task.TaskID != "task-001" {
		t.Errorf("expected task-001, got %s", task.TaskID)
	}
	if task.Status != TaskStatusQueued {
		t.Errorf("expected queued, got %s", task.Status)
	}
}

func TestCallGet(t *testing.T) {
	client, srv := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/call/task-001" {
			t.Fatalf("unexpected: %s %s", r.Method, r.URL.Path)
		}
		writeJSON(w, http.StatusOK, apiResponse{
			Success: true,
			Data: mustJSON(t, TaskResponse{
				TaskID: "task-001",
				Name:   "karaoke-maker",
				Status: TaskStatusSucceeded,
				Output: map[string]interface{}{"video_url": "https://example.com/r.mp4"},
			}),
		})
	})
	defer srv.Close()

	task, err := client.Call.Get("task-001")
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != TaskStatusSucceeded {
		t.Errorf("expected succeeded, got %s", task.Status)
	}
}

func TestCallCancel(t *testing.T) {
	client, srv := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/call/task-001/cancel" {
			t.Fatalf("unexpected: %s %s", r.Method, r.URL.Path)
		}
		writeJSON(w, http.StatusOK, apiResponse{
			Success: true,
			Data:    mustJSON(t, map[string]string{"message": "Task cancelled"}),
		})
	})
	defer srv.Close()

	if err := client.Call.Cancel("task-001"); err != nil {
		t.Fatal(err)
	}
}

func TestTasksList(t *testing.T) {
	client, srv := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/tasks" {
			t.Fatalf("unexpected: %s %s", r.Method, r.URL.Path)
		}
		if r.URL.Query().Get("page") != "1" || r.URL.Query().Get("page_size") != "20" {
			t.Fatalf("unexpected query: %s", r.URL.RawQuery)
		}
		writeJSON(w, http.StatusOK, apiResponse{
			Success: true,
			Data: mustJSON(t, TaskListResponse{
				Items: []TaskResponse{
					{TaskID: "task-001", Status: TaskStatusSucceeded},
					{TaskID: "task-002", Status: TaskStatusProcessing},
				},
				Pagination: PaginationMeta{Total: 2, Page: 1, PageSize: 20, TotalPages: 1},
			}),
		})
	})
	defer srv.Close()

	list, err := client.Tasks.List(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 2 {
		t.Errorf("expected 2 items, got %d", len(list.Items))
	}
}

func TestApisList(t *testing.T) {
	client, srv := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/apis" {
			t.Fatalf("unexpected: %s %s", r.Method, r.URL.Path)
		}
		if r.URL.Query().Get("page") != "1" || r.URL.Query().Get("page_size") != "20" {
			t.Fatalf("unexpected query: %s", r.URL.RawQuery)
		}
		writeJSON(w, http.StatusOK, apiResponse{
			Success: true,
			Data: mustJSON(t, APIListResponse{
				Items: []APIResponse{
					{ID: "1", Name: "Karaoke Maker", Slug: "karaoke-maker"},
					{ID: "2", Name: "Minimax Music", Slug: "minimax-music-2.6"},
				},
				Pagination: PaginationMeta{Total: 2, Page: 1, PageSize: 20, TotalPages: 1},
			}),
		})
	})
	defer srv.Close()

	list, err := client.Apis.List(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(list.Items))
	}
	if list.Items[0].Slug != "karaoke-maker" {
		t.Errorf("expected karaoke-maker, got %s", list.Items[0].Slug)
	}
}

func TestApisGet(t *testing.T) {
	client, srv := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/apis/karaoke-maker" {
			t.Fatalf("unexpected: %s %s", r.Method, r.URL.Path)
		}
		writeJSON(w, http.StatusOK, apiResponse{
			Success: true,
			Data: mustJSON(t, APIResponse{
				ID:          "1",
				Name:        "Karaoke Maker",
				Slug:        "karaoke-maker",
				Description: strPtr("Generate karaoke videos"),
				Status:      "published",
			}),
		})
	})
	defer srv.Close()

	api, err := client.Apis.Get("karaoke-maker")
	if err != nil {
		t.Fatal(err)
	}
	if api.Slug != "karaoke-maker" {
		t.Errorf("expected karaoke-maker, got %s", api.Slug)
	}
	if api.Description == nil || *api.Description != "Generate karaoke videos" {
		t.Errorf("unexpected description: %v", api.Description)
	}
}

func TestApisListWithFilters(t *testing.T) {
	client, srv := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/apis" {
			t.Fatalf("unexpected: %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("category") != "ai" || q.Get("search") != "video" || q.Get("sort_by") != "name" {
			t.Fatalf("unexpected query: %s", r.URL.RawQuery)
		}
		writeJSON(w, http.StatusOK, apiResponse{
			Success: true,
			Data: mustJSON(t, APIListResponse{
				Items:      []APIResponse{{ID: "1", Name: "Karaoke Maker", Slug: "karaoke-maker"}},
				Pagination: PaginationMeta{Total: 1, Page: 1, PageSize: 10, TotalPages: 1},
			}),
		})
	})
	defer srv.Close()

	list, err := client.Apis.List(&ListAPIOptions{
		Page:      1,
		PageSize:  10,
		Category:  "ai",
		Search:    "video",
		SortBy:    "name",
		SortOrder: "asc",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(list.Items))
	}
	if list.Items[0].Slug != "karaoke-maker" {
		t.Errorf("expected karaoke-maker, got %s", list.Items[0].Slug)
	}
}

func TestAuthenticationError(t *testing.T) {
	client, srv := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{
			Success: false,
			Error:   &responseError{Code: "UNAUTHORIZED", Message: "Invalid API key"},
		})
	})
	defer srv.Close()

	_, err := client.Tasks.List(nil)
	if _, ok := err.(*AuthenticationError); !ok {
		t.Fatalf("expected AuthenticationError, got %T: %v", err, err)
	}
}

func TestNotFoundError(t *testing.T) {
	client, srv := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotFound, apiResponse{
			Success: false,
			Error:   &responseError{Code: "NOT_FOUND", Message: "Task not found"},
		})
	})
	defer srv.Close()

	_, err := client.Call.Get("missing")
	if _, ok := err.(*NotFoundError); !ok {
		t.Fatalf("expected NotFoundError, got %T: %v", err, err)
	}
}

func TestRateLimitError(t *testing.T) {
	client, srv := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusTooManyRequests, apiResponse{
			Success: false,
			Error: &responseError{
				Code:    "RATE_LIMITED",
				Message: "Rate limit exceeded",
				Details: map[string]interface{}{"retry_after": float64(30)},
			},
		})
	})
	defer srv.Close()

	_, err := client.Call.Create("test", map[string]interface{}{"k": "v"})
	if rle, ok := err.(*RateLimitError); ok {
		if rle.RetryAfter() != 30 {
			t.Errorf("expected retry_after=30, got %d", rle.RetryAfter())
		}
	} else {
		t.Fatalf("expected RateLimitError, got %T: %v", err, err)
	}
}

func strPtr(s string) *string { return &s }

func mustJSON(t *testing.T, v interface{}) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
