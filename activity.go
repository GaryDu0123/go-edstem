package edstem

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// ActivityFilter selects which contributions to include in a user's activity.
type ActivityFilter string

const (
	ActivityAll      ActivityFilter = "all"
	ActivityThreads  ActivityFilter = "thread"
	ActivityAnswers  ActivityFilter = "answer"
	ActivityComments ActivityFilter = "comment"
)

// UserActivityOptions selects a course, filter, and page. Zero values omit the corresponding query parameters.
type UserActivityOptions struct {
	CourseID int64
	Limit    int
	Offset   int
	Filter   ActivityFilter
}

// UserActivity is one entry in the profile activity list. Ed groups answers and comments under Type "comment".
// Value.Type distinguishes answers from comments, and identifies the kind of thread for Type "thread".
type UserActivity struct {
	Type  string            `json:"type"`
	Value UserActivityValue `json:"value"`
}

// UserActivityValue holds the fields returned for a contribution.
// Thread entries use Title and Category. Comment and answer entries use ThreadTitle and ThreadCategory.
type UserActivityValue struct {
	ID                   int64     `json:"id"`
	Type                 string    `json:"type"`
	Document             string    `json:"document"`
	CourseID             int64     `json:"course_id"`
	CourseName           string    `json:"course_name"`
	CourseCode           string    `json:"course_code"`
	CreatedAt            time.Time `json:"created_at"`
	Title                string    `json:"title"`
	Category             string    `json:"category"`
	Subcategory          string    `json:"subcategory"`
	Subsubcategory       string    `json:"subsubcategory"`
	IsPrivate            bool      `json:"is_private"`
	ApprovedStatus       string    `json:"approved_status"`
	ThreadID             int64     `json:"thread_id"`
	ThreadTitle          string    `json:"thread_title"`
	ThreadCategory       string    `json:"thread_category"`
	ThreadSubcategory    string    `json:"thread_subcategory"`
	ThreadSubsubcategory string    `json:"thread_subsubcategory"`
}

// ListUserActivity returns one page of threads, answers, and comments visible to the caller.
func (c *Client) ListUserActivity(ctx context.Context, userID int64, opts UserActivityOptions) ([]UserActivity, error) {
	if opts.Limit < 0 || opts.Offset < 0 {
		return nil, fmt.Errorf("edstem: negative pagination parameter")
	}
	query := url.Values{}
	if opts.CourseID != 0 {
		query.Set("course_id", strconv.FormatInt(opts.CourseID, 10))
	}
	if opts.Limit > 0 {
		query.Set("limit", strconv.Itoa(min(opts.Limit, 50)))
	}
	if opts.Offset > 0 {
		query.Set("offset", strconv.Itoa(opts.Offset))
	}
	if opts.Filter != "" {
		query.Set("filter", string(opts.Filter))
	}
	path := fmt.Sprintf("/users/%d/profile/activity", userID)
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	return resource[[]UserActivity](c, ctx, "GET", path, "items", nil)
}
