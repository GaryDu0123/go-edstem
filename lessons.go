package edstem

import (
	"context"
	"fmt"
)

// ListLessons reads the course's lesson list on installations that expose Ed Lessons.
func (c *Client) ListLessons(ctx context.Context, courseID int64) ([]Lesson, error) {
	return resource[[]Lesson](c, ctx, "GET", fmt.Sprintf("/courses/%d/lessons", courseID), "lessons", nil)
}

// GetLesson requests the student view of a lesson and its slide metadata.
func (c *Client) GetLesson(ctx context.Context, id int64) (*Lesson, error) {
	return resource[*Lesson](c, ctx, "GET", fmt.Sprintf("/lessons/%d?view=1", id), "lesson", nil)
}
