# TurboAPI SDK (Go)

Go client for calling AI services through [TurboAPI](https://turboapi.ai).

## Installation

```bash
go get github.com/turboapi/turboapi-sdk-go
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    turboapi "github.com/turboapi/turboapi-sdk-go"
)

func main() {
    client := turboapi.NewClient("tbp_your_api_key")

    // Create a task and wait for result
    task, err := client.Call.CreateAndWait("karaoke-maker", map[string]interface{}{
        "audio_file": "https://example.com/song.mp3",
        "task_key":   "my-first-task",
    }, &turboapi.CreateAndWaitOptions{
        Timeout: 5 * time.Minute,
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Task %s completed with status: %s\n", task.TaskID, task.Status)
    fmt.Printf("Output: %+v\n", task.Output)

    // Manual two-step
    task, _ = client.Call.Create("some-api", map[string]interface{}{"key": "value"})
    fmt.Printf("Created task: %s (status: %s)\n", task.TaskID, task.Status)

    // Poll for status
    task, _ = client.Call.Get(task.TaskID)
    if task.Status.IsTerminal() {
        fmt.Printf("Final output: %+v\n", task.Output)
    }

    // Cancel a queued task
    _ = client.Call.Cancel(task.TaskID)

    // List recent tasks
    list, _ := client.Tasks.List(&turboapi.ListOptions{
        Status:   turboapi.TaskStatusSucceeded,
        Page:     1,
        PageSize: 10,
    })
    for _, t := range list.Items {
        fmt.Printf("- %s (%s)\n", t.Name, t.Status)
    }

    // Browse available APIs
    apis, _ := client.Apis.List(&turboapi.ListAPIOptions{
        Category: "ai",
        Search:   "video",
    })
    for _, api := range apis.Items {
        fmt.Printf("- %s (%s)\n", api.Name, api.Slug)
    }

    // Get API detail
    detail, _ := client.Apis.Get("karaoke-maker")
    fmt.Printf("API: %s — %s\n", detail.Name, *detail.Description)
}
```

## API

### Client

```go
client := turboapi.NewClient(apiKey)
// With options:
client := turboapi.NewClient(apiKey,
    turboapi.WithBaseURL("https://custom.api.com/api/v1"),
    turboapi.WithTimeout(10 * time.Second),
)
```

### Call Module

| Method | Description |
|--------|-------------|
| `Create(slugID, input)` | Submit a task |
| `Get(taskID)` | Get task status & result |
| `Cancel(taskID)` | Cancel a queued task |
| `CreateAndWait(slugID, input, opts)` | Submit & block until complete |

### Tasks Module

| Method | Description |
|--------|-------------|
| `List(opts)` | List your tasks with filters |
| `Get(taskID)` | Get task detail |
| `Logs(taskID, opts)` | Get execution logs |

### Apis Module

| Method | Description |
|--------|-------------|
| `List(opts)` | Browse available APIs in the marketplace |
| `Get(slug)` | Get details of a specific API |
| `Categories(opts)` | List API categories |

## Error Handling

```go
task, err := client.Call.CreateAndWait("some-api", input, nil)
if err != nil {
    switch e := err.(type) {
    case *turboapi.AuthenticationError:
        fmt.Println("Check your API key")
    case *turboapi.RateLimitError:
        fmt.Printf("Retry after %ds\n", e.RetryAfter())
    case *turboapi.NotFoundError:
        fmt.Println("Task or API not found")
    case *turboapi.TimeoutError:
        fmt.Println("Task did not complete in time")
    default:
        fmt.Println("Error:", err)
    }
}
```
