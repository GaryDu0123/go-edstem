package edstem

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestAdditionalThreadActions(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		action  string
		enabled bool
		set     func(*Client, context.Context, int64, bool) error
	}{
		{"pin", true, (*Client).SetThreadPinned},
		{"unpin", false, (*Client).SetThreadPinned},
		{"endorse", true, (*Client).SetThreadEndorsed},
		{"unendorse", false, (*Client).SetThreadEndorsed},
		{"star", true, (*Client).SetThreadStarred},
		{"unstar", false, (*Client).SetThreadStarred},
	}
	for _, tc := range cases {
		t.Run(tc.action, func(t *testing.T) {
			client := serve(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" || r.URL.Path != "/api/threads/41/"+tc.action {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				w.WriteHeader(http.StatusNoContent)
			})
			if err := tc.set(client, ctx, 41, tc.enabled); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestUserActivity(t *testing.T) {
	client := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.RequestURI() != "/api/users/2/profile/activity?course_id=9&filter=all&limit=50&offset=5" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		fmt.Fprint(w, `{"items":[
   {"type":"thread","value":{"id":41,"type":"announcement","title":"Deadline","course_id":9,"created_at":"2026-11-28T17:00:00-05:00"}},
   {"type":"comment","value":{"id":42,"type":"answer","thread_id":41,"thread_title":"Deadline"}}
  ]}`)
	})
	items, err := client.ListUserActivity(context.Background(), 2, UserActivityOptions{CourseID: 9, Limit: 60, Offset: 5, Filter: ActivityAll})
	if err != nil || len(items) != 2 {
		t.Fatalf("activity: %+v %v", items, err)
	}
	if items[0].Value.Title != "Deadline" || items[0].Value.CreatedAt.UTC().Hour() != 22 ||
		items[1].Type != "comment" || items[1].Value.Type != "answer" || items[1].Value.ThreadID != 41 {
		t.Fatalf("unexpected activity: %+v", items)
	}
}

func TestFileFromURLAndThreadDetails(t *testing.T) {
	const source = "https://example.com/course.pdf"
	client := serve(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /api/files/url":
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["url"] != source || r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("unexpected upload request: %+v %v", body, err)
			}
			fmt.Fprint(w, `{"file":{"id":"abc","user_id":2}}`)
		case "GET /api/threads/41", "GET /api/courses/9/threads/3":
			fmt.Fprint(w, `{"thread":{"id":41},"users":[{"id":2,"avatar":"xyz","course_role":"student"}]}`)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
			http.NotFound(w, r)
		}
	})
	ctx := context.Background()
	file, err := client.UploadFileFromURL(ctx, source)
	if err != nil || file.ID != "abc" || file.UserID != 2 {
		t.Fatalf("file: %+v %v", file, err)
	}
	for _, get := range []func() (*ThreadDetails, error){
		func() (*ThreadDetails, error) { return client.GetThreadDetails(ctx, 41) },
		func() (*ThreadDetails, error) { return client.GetThreadDetailsByNumber(ctx, 9, 3) },
	} {
		details, err := get()
		if err != nil || details.Thread.ID != 41 || len(details.Users) != 1 || details.Users[0].Avatar != "xyz" {
			t.Fatalf("details: %+v %v", details, err)
		}
	}
}
