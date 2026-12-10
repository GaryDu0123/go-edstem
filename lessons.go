package edstem

import (
	"context"
	"encoding/json"
	"fmt"
)

// ListLessons reads the course's lesson list on installations that expose Ed Lessons.
func (c *Client) ListLessons(ctx context.Context, courseID int64) ([]Lesson, error) {
	return resource[[]Lesson](c, ctx, "GET", fmt.Sprintf("/courses/%d/lessons", courseID), "lessons", nil)
}

// ListLessonsWithModules reads the course's lessons together with the modules
// staff group them into (such as "Week 3" or "Assignments"). A lesson's ModuleID
// names its module; lessons outside any module have a nil ModuleID.
func (c *Client) ListLessonsWithModules(ctx context.Context, courseID int64) (*LessonList, error) {
	var envelope map[string]json.RawMessage
	if err := c.request(ctx, "GET", fmt.Sprintf("/courses/%d/lessons", courseID), "", nil, &envelope); err != nil {
		return nil, err
	}
	lessons, err := unpack[[]Lesson](envelope, "lessons")
	if err != nil {
		return nil, err
	}
	list := &LessonList{Lessons: lessons}
	// Older installations omit modules; that is not an error.
	if data := envelope["modules"]; len(data) > 0 && string(data) != "null" {
		if err := json.Unmarshal(data, &list.Modules); err != nil {
			return nil, err
		}
	}
	return list, nil
}

// GetLesson requests the student view of a lesson and its slide metadata.
func (c *Client) GetLesson(ctx context.Context, id int64) (*Lesson, error) {
	return resource[*Lesson](c, ctx, "GET", fmt.Sprintf("/lessons/%d?view=1", id), "lesson", nil)
}
