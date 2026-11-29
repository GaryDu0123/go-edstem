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
