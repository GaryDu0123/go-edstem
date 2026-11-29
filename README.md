# go-edstem

English · [简体中文](README.zh-CN.md)

An unofficial Ed SDK for Go 1.22 and later. The package is named `edstem` and uses only the Go standard library.

## Getting started

From your application's Go module, install the SDK from the private GitHub repository. Your Git credentials must have read access.

```powershell
$env:GOPRIVATE = 'github.com/GaryDu0123/go-edstem'
go get 'github.com/GaryDu0123/go-edstem@master'
```

Set `ED_API_TOKEN` before running the example. The default API base URL is `https://us.edstem.org/api`. For another region, set `Config.BaseURL` to the API server shown on your Ed account's API Tokens page.

The example prints your enrolled courses and the announcements on the first page of each course's discussion threads.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/GaryDu0123/go-edstem"
)

func main() {
	client, err := edstem.NewClient(os.Getenv("ED_API_TOKEN"), nil)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	account, err := client.Me(ctx)
	if err != nil {
		log.Fatal(err)
	}

	for _, enrollment := range account.Courses {
		course := enrollment.Course
		fmt.Println(course.Code, course.Name)

		threads, err := client.ListThreads(ctx, course.ID, edstem.ThreadListOptions{
			Limit: 30,
			Sort:  "new",
		})
		if err != nil {
			log.Fatal(err)
		}
		for _, thread := range threads {
			if thread.Type == "announcement" {
				fmt.Println(thread.ID, thread.Title, thread.CreatedAt)
			}
		}
	}
}
```

## API reference

### Account and courses

| Method | Description |
| --- | --- |
| `Me` | Read the authenticated user, course enrollments, and roles. |

### User activity

| Method | Description |
| --- | --- |
| `ListUserActivity` | List posts, answers, and comments by user ID. Supports course and activity filters and up to 50 results per page. Use `Value.Type` to distinguish answers from comments. |

### Reading discussion threads

| Method | Description |
| --- | --- |
| `ListThreads` | List course threads using `Limit`, `Offset`, and `Sort`. Advance the offset by the number of results returned and stop at an empty page. |
| `GetThread` | Read a thread, its answers, and nested comments by global thread ID. |
| `GetThreadByNumber` | Read a thread, its answers, and nested comments by course ID and the displayed `#number`. |
| `GetThreadDetails` | Read a thread and its participant profiles by global thread ID. |
| `GetThreadDetailsByNumber` | Read a thread and its participant profiles by course ID and displayed `#number`. |

### Writing discussion threads

| Method | Description |
| --- | --- |
| `CreateThread` | Create a thread in a course. Supply the body as Ed XML. |
| `UpdateThread` | Update a thread by global ID. A patch sends only non-nil fields, including pointers to `false` or an empty string. |

Example Ed XML body

```xml
<document version="2.0"><paragraph>Hello</paragraph></document>
```

### Discussion thread actions

| Method | Description |
| --- | --- |
| `SetThreadLocked` | Lock or unlock a thread by global ID. |
| `SetThreadPinned` | Pin or unpin a thread by global ID. |
| `SetThreadEndorsed` | Endorse a thread or remove its endorsement by global ID. |
| `SetThreadStarred` | Add or remove the authenticated user's star on a thread by global ID. |

### Lessons (experimental)

| Method | Description |
| --- | --- |
| `ListLessons` | List lessons for a course. |
| `GetLesson` | Read lesson details and available slide metadata. `DueAt` is nil when the server supplies no deadline. |

### Files

| Method | Description |
| --- | --- |
| `UploadFile` | Upload a file from an `io.Reader` with a filename and MIME type. The SDK buffers the file in memory. |
| `UploadFileFromURL` | Ask Ed to import a file from an HTTP or HTTPS URL and return the file metadata. |

## Client behavior

Every method accepts a `context.Context`. The default HTTP client has a 30-second timeout. Set `Config.HTTPClient` to customize the transport or timeout.

A non-2xx response returns an `*edstem.APIError`. Use `errors.As` to inspect `StatusCode`, `Body`, and `RetryAfter`. The SDK does not automatically retry writes. Timestamps retain the offset reported by Ed. A discussion thread's `CreatedAt` records when it was posted, and a lesson's `DueAt` records its deadline.

## Live smoke test

From the SDK checkout, set `ED_API_TOKEN` and run the program below. It uses the US server unless `ED_API_BASE_URL` specifies a different API server.

```powershell
go run ./cmd/edstem-smoke
go run ./cmd/edstem-smoke -course 12345 -limit 5
go run ./cmd/edstem-smoke -course 12345 -lessons
```

The first command lists your courses. Use a course ID from that output in the next commands. Run `go run ./cmd/edstem-smoke -h` for options to read a specific thread or lesson and list your activity. The program makes only read requests.

## Testing

Run `go test ./...` and `go vet ./...`. Tests use simulated HTTP responses. Endpoint availability depends on the Ed deployment, course features, and account permissions.

## References

- [edapi HTTP documentation](https://github.com/smartspot2/edapi/blob/master/docs/api_docs.md)
- [edstem Rust client](https://docs.rs/edstem/latest/edstem/)
- [hschafer/edstem](https://github.com/hschafer/edstem)
- [edapi-fork](https://pypi.org/project/edapi-fork/)
- [edstem-api](https://pypi.org/project/edstem-api/)
