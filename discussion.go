package edstem

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// Me retrieves the authenticated user and their course enrollments in a single request.
func (c *Client) Me(ctx context.Context) (*Account, error) {
	var account Account
	if err := c.request(ctx, "GET", "/user", "", nil, &account); err != nil {
		return nil, err
	}
	if account.User.ID == 0 {
		return nil, fmt.Errorf("edstem: response missing user ID")
	}
	return &account, nil
}

// ThreadListOptions selects one page. Zero values use the server defaults.
type ThreadListOptions struct {
	Limit, Offset int
	Sort          string
}

func (c *Client) ListThreads(ctx context.Context, courseID int64, opts ThreadListOptions) ([]Thread, error) {
	if opts.Limit < 0 || opts.Offset < 0 {
		return nil, fmt.Errorf("edstem: negative pagination parameter")
	}
	path := fmt.Sprintf("/courses/%d/threads", courseID)
	q := url.Values{}
	if opts.Limit > 0 {
		q.Set("limit", strconv.Itoa(opts.Limit))
	}
	if opts.Offset > 0 {
		q.Set("offset", strconv.Itoa(opts.Offset))
	}
	if opts.Sort != "" {
		q.Set("sort", opts.Sort)
	}
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	return resource[[]Thread](c, ctx, "GET", path, "threads", nil)
}

// GetThread looks up a thread by its global ID.
func (c *Client) GetThread(ctx context.Context, id int64) (*Thread, error) {
	return resource[*Thread](c, ctx, "GET", fmt.Sprintf("/threads/%d", id), "thread", nil)
}

// GetThreadByNumber looks up the #number displayed within a course.
func (c *Client) GetThreadByNumber(ctx context.Context, courseID, number int64) (*Thread, error) {
	return resource[*Thread](c, ctx, "GET", fmt.Sprintf("/courses/%d/threads/%d", courseID, number), "thread", nil)
}

// NewThread contains the creation fields. Content is an Ed XML document.
type NewThread struct {
	Type              string `json:"type"`
	Title             string `json:"title"`
	Content           string `json:"content"`
	Category          string `json:"category"`
	Subcategory       string `json:"subcategory"`
	Subsubcategory    string `json:"subsubcategory"`
	IsPinned          bool   `json:"is_pinned"`
	IsPrivate         bool   `json:"is_private"`
	IsAnonymous       bool   `json:"is_anonymous"`
	IsMegathread      bool   `json:"is_megathread"`
	AnonymousComments bool   `json:"anonymous_comments"`
}

// ThreadPatch sends only non-nil fields, including explicit false and empty strings.
type ThreadPatch struct {
	Type              *string `json:"type,omitempty"`
	Title             *string `json:"title,omitempty"`
	Content           *string `json:"content,omitempty"`
	Category          *string `json:"category,omitempty"`
	Subcategory       *string `json:"subcategory,omitempty"`
	Subsubcategory    *string `json:"subsubcategory,omitempty"`
	IsPinned          *bool   `json:"is_pinned,omitempty"`
	IsPrivate         *bool   `json:"is_private,omitempty"`
	IsAnonymous       *bool   `json:"is_anonymous,omitempty"`
	IsMegathread      *bool   `json:"is_megathread,omitempty"`
	AnonymousComments *bool   `json:"anonymous_comments,omitempty"`
}

func (c *Client) CreateThread(ctx context.Context, courseID int64, input NewThread) (*Thread, error) {
	return resource[*Thread](c, ctx, "POST", fmt.Sprintf("/courses/%d/threads", courseID), "thread", map[string]NewThread{"thread": input})
}

func (c *Client) UpdateThread(ctx context.Context, id int64, patch ThreadPatch) (*Thread, error) {
	return resource[*Thread](c, ctx, "PUT", fmt.Sprintf("/threads/%d", id), "thread", map[string]ThreadPatch{"thread": patch})
}

// SetThreadLocked locks or unlocks a thread by global ID.
func (c *Client) SetThreadLocked(ctx context.Context, id int64, locked bool) error {
	return c.setThreadAction(ctx, id, locked, "lock", "unlock")
}

// SetThreadPinned pins or unpins a thread by global ID.
func (c *Client) SetThreadPinned(ctx context.Context, id int64, pinned bool) error {
	return c.setThreadAction(ctx, id, pinned, "pin", "unpin")
}

// SetThreadEndorsed adds or removes an endorsement on a thread by global ID.
func (c *Client) SetThreadEndorsed(ctx context.Context, id int64, endorsed bool) error {
	return c.setThreadAction(ctx, id, endorsed, "endorse", "unendorse")
}

// SetThreadStarred adds or removes the authenticated user's star on a thread by global ID.
func (c *Client) SetThreadStarred(ctx context.Context, id int64, starred bool) error {
	return c.setThreadAction(ctx, id, starred, "star", "unstar")
}

func (c *Client) setThreadAction(ctx context.Context, id int64, enabled bool, enable, disable string) error {
	action := disable
	if enabled {
		action = enable
	}
	return c.request(ctx, "POST", fmt.Sprintf("/threads/%d/%s", id, action), "", nil, nil)
}

// ThreadDetails contains a thread and the profiles of its participants.
type ThreadDetails struct {
	Thread *Thread `json:"thread"`
	Users  []User  `json:"users"`
}

// GetThreadDetails retrieves thread details by global ID.
func (c *Client) GetThreadDetails(ctx context.Context, id int64) (*ThreadDetails, error) {
	return c.getThreadDetails(ctx, fmt.Sprintf("/threads/%d", id))
}

// GetThreadDetailsByNumber retrieves thread details by course ID and displayed number.
func (c *Client) GetThreadDetailsByNumber(ctx context.Context, courseID, number int64) (*ThreadDetails, error) {
	return c.getThreadDetails(ctx, fmt.Sprintf("/courses/%d/threads/%d", courseID, number))
}

func (c *Client) getThreadDetails(ctx context.Context, path string) (*ThreadDetails, error) {
	var details ThreadDetails
	if err := c.request(ctx, "GET", path, "", nil, &details); err != nil {
		return nil, err
	}
	if details.Thread == nil {
		return nil, fmt.Errorf("edstem: response missing %q", "thread")
	}
	return &details, nil
}
