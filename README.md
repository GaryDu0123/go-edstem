# go-edstem

English · [简体中文](README.zh-CN.md)

An unofficial Ed API client for Go 1.22+. Uses only the standard library.

## Install

```sh
go get github.com/GaryDu0123/go-edstem
```

## Quick start

Set `ED_API_TOKEN` to your personal Ed API token. This example lists the courses you are enrolled in.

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

	account, err := client.Me(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	for _, enrollment := range account.Courses {
		fmt.Println(enrollment.Course.ID, enrollment.Course.Code, enrollment.Course.Name)
	}
}
```

The default API server is `https://us.edstem.org/api`. Set `edstem.Config.BaseURL` to the server shown on your Ed API Tokens page when using another region.

## API reference

`ctx` is a `context.Context`. For thread actions, pass `true` to enable the action or `false` to undo it.

### Account and courses

| Example call | Description |
| --- | --- |
| `client.Me(ctx)` | Read the authenticated user, course enrollments, and roles. |

### User activity

| Example call | Description |
| --- | --- |
| `client.ListUserActivity(ctx, userID, edstem.UserActivityOptions{Limit: 20})` | List posts, answers, and comments by user ID. Supports course and activity filters and up to 50 results per page. Use `Value.Type` to distinguish answers from comments. |

### Reading discussion threads

| Example call | Description |
| --- | --- |
| `client.ListThreads(ctx, courseID, edstem.ThreadListOptions{Limit: 20, Sort: "new"})` | List course threads using `Limit`, `Offset`, and `Sort`. Advance the offset by the number of results returned and stop at an empty page. |
| `client.GetThread(ctx, threadID)` | Read a thread, its answers, and nested comments by global thread ID. |
| `client.GetThreadByNumber(ctx, courseID, number)` | Read a thread, its answers, and nested comments by course ID and the displayed `#number`. |
| `client.GetThreadDetails(ctx, threadID)` | Read a thread and its participant profiles by global thread ID. |
| `client.GetThreadDetailsByNumber(ctx, courseID, number)` | Read a thread and its participant profiles by course ID and displayed `#number`. |

### Writing discussion threads

| Example call | Description |
| --- | --- |
| `client.CreateThread(ctx, courseID, input)` | Create a thread in a course. Supply the body as Ed XML. |
| `client.UpdateThread(ctx, threadID, patch)` | Update a thread by global ID. A patch sends only non-nil fields, including pointers to `false` or an empty string. |

Pass an `edstem.NewThread` as `input` and an `edstem.ThreadPatch` as `patch`. The `Content` field uses Ed XML.

```xml
<document version="2.0"><paragraph>Hello</paragraph></document>
```

### Discussion thread actions

| Example call | Description |
| --- | --- |
| `client.SetThreadLocked(ctx, threadID, true)` | Lock or unlock a thread by global ID. |
| `client.SetThreadPinned(ctx, threadID, true)` | Pin or unpin a thread by global ID. |
| `client.SetThreadEndorsed(ctx, threadID, true)` | Endorse a thread or remove its endorsement by global ID. |
| `client.SetThreadStarred(ctx, threadID, true)` | Add or remove the authenticated user's star on a thread by global ID. |

### Lessons (experimental)

| Example call | Description |
| --- | --- |
| `client.ListLessons(ctx, courseID)` | List lessons for a course with the authenticated user's progress: `Kind` (`content` or `attempt`), `Status` (`unattempted`, `attempted` or `completed`), `SubmittedAt`, visibility flags, and course-wide and `Effective*` dates (the latter include the user's overrides, such as extensions). |
| `client.ListLessonsWithModules(ctx, courseID)` | Like `ListLessons`, and also returns the course's lesson modules (`ID`, `Name`), which each lesson's `ModuleID` refers to. |
| `client.GetLesson(ctx, lessonID)` | Read lesson details and available slide metadata. `DueAt` is nil when the server supplies no deadline. |

### Files

| Example call | Description |
| --- | --- |
| `client.UploadFile(ctx, filename, mediaType, reader)` | Upload a file from an `io.Reader` with a filename and MIME type. The SDK buffers the file in memory. |
| `client.UploadFileFromURL(ctx, sourceURL)` | Ask Ed to import a file from an HTTP or HTTPS URL and return the file metadata. |

Run `go test ./...` to test with simulated HTTP responses.

## References

- [edapi HTTP documentation](https://github.com/smartspot2/edapi/blob/master/docs/api_docs.md)
- [edstem Rust client](https://docs.rs/edstem/latest/edstem/)
- [hschafer/edstem](https://github.com/hschafer/edstem)
- [edapi-fork](https://pypi.org/project/edapi-fork/)
- [edstem-api](https://pypi.org/project/edstem-api/)
