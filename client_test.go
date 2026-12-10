package edstem

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type handlerTransport http.HandlerFunc

func (h handlerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if err := r.Context().Err(); err != nil {
		return nil, err
	}
	w := httptest.NewRecorder()
	h(w, r)
	return w.Result(), nil
}

func serve(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	transport := handlerTransport(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer example" {
			t.Error("missing bearer token")
		}
		handler(w, r)
	})
	c, err := NewClient("example", &Config{HTTPClient: &http.Client{Transport: transport}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestAccountAndThreads(t *testing.T) {
	ctx := context.Background()
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error(r.Method)
		}
		switch r.URL.Path {
		case "/api/user":
			fmt.Fprint(w, `{"user":{"id":2},"courses":[{"course":{"id":9},"role":{"role":"student"}}]}`)
		case "/api/courses/9/threads":
			if r.URL.RawQuery != "limit=5&offset=10&sort=new" {
				t.Error(r.URL)
			}
			fmt.Fprint(w, `{"threads":[{"id":41,"number":3}]}`)
		case "/api/threads/41", "/api/courses/9/threads/3":
			fmt.Fprint(w, `{"thread":{"id":41,"created_at":"2026-11-28T17:14:00-05:00","answers":[{"comments":[{"id":7}]}]}}`)
		default:
			t.Error(r.URL)
			http.NotFound(w, r)
		}
	})
	a, err := c.Me(ctx)
	if err != nil || len(a.Courses) != 1 || a.Courses[0].Role.Role != "student" {
		t.Fatalf("Me: %+v %v", a, err)
	}
	page, err := c.ListThreads(ctx, 9, ThreadListOptions{Limit: 5, Offset: 10, Sort: "new"})
	if err != nil || len(page) != 1 || page[0].Number != 3 {
		t.Fatalf("page: %+v %v", page, err)
	}
	thread, err := c.GetThread(ctx, 41)
	if err != nil || len(thread.Answers) != 1 || thread.Answers[0].Comments[0].ID != 7 {
		t.Fatalf("thread: %+v %v", thread, err)
	}
	thread, err = c.GetThreadByNumber(ctx, 9, 3)
	if err != nil || thread.ID != 41 || thread.CreatedAt.UTC().Hour() != 22 {
		t.Fatalf("by number: %+v %v", thread, err)
	}
}

func TestThreadWrites(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /api/courses/9/threads", "PUT /api/threads/41":
			var body struct{ Thread map[string]any }
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if r.Method == "POST" && (body.Thread["title"] != "hello" || body.Thread["anonymous_comments"] != false) {
				t.Error(body)
			}
			if r.Method == "PUT" && (len(body.Thread) != 2 || body.Thread["is_private"] != false || body.Thread["subcategory"] != "") {
				t.Error(body)
			}
			fmt.Fprint(w, `{"status":"ok","thread":{"id":41}}`)
		case "POST /api/threads/41/lock", "POST /api/threads/41/unlock":
			w.WriteHeader(204)
		default:
			t.Error(r.Method, r.URL)
			http.NotFound(w, r)
		}
	})
	ctx := context.Background()
	_, err := c.CreateThread(ctx, 9, NewThread{Title: "hello"})
	if err != nil {
		t.Fatal(err)
	}
	flag, sub := false, ""
	_, err = c.UpdateThread(ctx, 41, ThreadPatch{IsPrivate: &flag, Subcategory: &sub})
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []bool{true, false} {
		if err = c.SetThreadLocked(ctx, 41, v); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLessonsAndUpload(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.RequestURI() {
		case "GET /api/courses/9/lessons":
			fmt.Fprint(w, `{"lessons":[{"id":4,"due_at":null}]}`)
		case "GET /api/lessons/4?view=1":
			fmt.Fprint(w, `{"lesson":{"id":4,"slides":[{"id":7}]}}`)
		case "POST /api/files":
			f, h, err := r.FormFile("attachment")
			if err != nil {
				t.Error(err)
				return
			}
			defer f.Close()
			b, err := io.ReadAll(f)
			if err != nil || string(b) != "hello" || h.Filename != "hello.txt" || h.Header.Get("Content-Type") != "text/plain" {
				t.Error("bad attachment")
			}
			fmt.Fprint(w, `{"file":{"id":"abc","filename":"hello.txt"}}`)
		default:
			t.Error(r.URL)
			http.NotFound(w, r)
		}
	})
	ctx := context.Background()
	l, err := c.ListLessons(ctx, 9)
	if err != nil || len(l) != 1 || l[0].DueAt != nil {
		t.Fatal(l, err)
	}
	lesson, err := c.GetLesson(ctx, 4)
	if err != nil || len(lesson.Slides) != 1 {
		t.Fatal(lesson, err)
	}
	f, err := c.UploadFile(ctx, "hello.txt", "text/plain", strings.NewReader("hello"))
	if err != nil || f.ID != "abc" {
		t.Fatal(f, err)
	}
}

func TestErrors(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/threads/1":
			w.Header().Set("Retry-After", "60")
			http.Error(w, "rate limited", 429)
		case "/api/threads/2":
			fmt.Fprint(w, "<html>")
		default:
			fmt.Fprint(w, "{}")
		}
	})
	_, err := c.GetThread(context.Background(), 1)
	var api *APIError
	if !errors.As(err, &api) || api.StatusCode != 429 || api.RetryAfter != "60" {
		t.Fatal(err)
	}
	for _, id := range []int64{2, 3} {
		if _, err = c.GetThread(context.Background(), id); err == nil {
			t.Fatal("expected invalid response")
		}
	}
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Minute))
	defer cancel()
	if _, err = c.Me(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

func TestLessonProgressFields(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RequestURI() != "/api/courses/9/lessons" {
			t.Error(r.URL)
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"lessons":[
			{"id":1,"type":"general","kind":"attempt","state":"active","status":"completed",
			 "is_hidden":false,"is_unlisted":false,"late_submissions":true,
			 "available_at":"2026-03-01T00:00:00Z","due_at":"2026-03-08T12:59:00Z","locked_at":null,
			 "effective_available_at":"2026-03-01T00:00:00Z","effective_due_at":"2026-03-10T12:59:00Z",
			 "effective_locked_at":"2026-03-15T12:59:00Z","submitted_at":"2026-03-07T09:30:00Z",
			 "slides":[{"id":7,"type":"code","status":"completed"}]},
			{"id":2,"type":"python","kind":"content","state":"scheduled","status":"unattempted",
			 "is_hidden":true,"is_unlisted":true,"late_submissions":false,
			 "due_at":null,"effective_due_at":null,"submitted_at":null,"slides":[],"module_id":4}
		],"modules":[{"id":4,"course_id":9,"name":"Week 1","user_id":3}]}`)
	})
	lessons, err := c.ListLessons(context.Background(), 9)
	if err != nil || len(lessons) != 2 {
		t.Fatal(lessons, err)
	}
	list, err := c.ListLessonsWithModules(context.Background(), 9)
	if err != nil || len(list.Lessons) != 2 || len(list.Modules) != 1 {
		t.Fatal(list, err)
	}
	if module := list.Modules[0]; module.ID != 4 || module.CourseID != 9 || module.Name != "Week 1" {
		t.Errorf("unexpected module: %+v", module)
	}
	if id := list.Lessons[1].ModuleID; id == nil || *id != 4 || list.Lessons[0].ModuleID != nil {
		t.Errorf("unexpected lesson module IDs: %v, %v", list.Lessons[0].ModuleID, id)
	}
	at := func(value string) time.Time {
		parsed, err := time.Parse(time.RFC3339, value)
		if err != nil {
			t.Fatal(err)
		}
		return parsed
	}
	same := func(name string, got *time.Time, want string) {
		t.Helper()
		if want == "" {
			if got != nil {
				t.Errorf("%s = %v, want nil", name, got)
			}
			return
		}
		if got == nil || !got.Equal(at(want)) {
			t.Errorf("%s = %v, want %s", name, got, want)
		}
	}
	attempt, content := lessons[0], lessons[1]
	if attempt.Kind != "attempt" || attempt.State != "active" || attempt.Status != "completed" ||
		attempt.IsHidden || attempt.IsUnlisted || !attempt.LateSubmissions || attempt.Type != "general" {
		t.Errorf("unexpected attempt lesson flags: %+v", attempt)
	}
	same("AvailableAt", attempt.AvailableAt, "2026-03-01T00:00:00Z")
	same("DueAt", attempt.DueAt, "2026-03-08T12:59:00Z")
	same("LockedAt", attempt.LockedAt, "")
	same("EffectiveAvailableAt", attempt.EffectiveAvailableAt, "2026-03-01T00:00:00Z")
	same("EffectiveDueAt", attempt.EffectiveDueAt, "2026-03-10T12:59:00Z")
	same("EffectiveLockedAt", attempt.EffectiveLockedAt, "2026-03-15T12:59:00Z")
	same("SubmittedAt", attempt.SubmittedAt, "2026-03-07T09:30:00Z")
	if len(attempt.Slides) != 1 || attempt.Slides[0].Type != "code" || attempt.Slides[0].Status != "completed" {
		t.Errorf("unexpected slides: %+v", attempt.Slides)
	}
	if content.Kind != "content" || content.State != "scheduled" || content.Status != "unattempted" ||
		!content.IsHidden || !content.IsUnlisted || content.LateSubmissions {
		t.Errorf("unexpected content lesson flags: %+v", content)
	}
	same("content DueAt", content.DueAt, "")
	same("content EffectiveDueAt", content.EffectiveDueAt, "")
	same("content SubmittedAt", content.SubmittedAt, "")
}
