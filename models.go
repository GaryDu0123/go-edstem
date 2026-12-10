package edstem

import "time"

type User struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	CourseRole string `json:"course_role"`
	Avatar     string `json:"avatar"`
	Role       string `json:"role"`
}
type Course struct {
	ID      int64  `json:"id"`
	Code    string `json:"code"`
	Name    string `json:"name"`
	Year    string `json:"year"`
	Session string `json:"session"`
}
type Enrollment struct {
	Course Course `json:"course"`
	Role   struct {
		Role string `json:"role"`
	} `json:"role"`
}
type Account struct {
	User    User         `json:"user"`
	Courses []Enrollment `json:"courses"`
}

type Comment struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Content   string    `json:"content"`
	Document  string    `json:"document"`
	CreatedAt time.Time `json:"created_at"`
	Comments  []Comment `json:"comments"`
}

type Thread struct {
	ID             int64      `json:"id"`
	Number         int64      `json:"number"`
	CourseID       int64      `json:"course_id"`
	UserID         int64      `json:"user_id"`
	Type           string     `json:"type"`
	Title          string     `json:"title"`
	Content        string     `json:"content"`
	Document       string     `json:"document"`
	Category       string     `json:"category"`
	Subcategory    string     `json:"subcategory"`
	Subsubcategory string     `json:"subsubcategory"`
	IsPinned       bool       `json:"is_pinned"`
	IsPrivate      bool       `json:"is_private"`
	IsLocked       bool       `json:"is_locked"`
	IsEndorsed     bool       `json:"is_endorsed"`
	IsStarred      bool       `json:"is_starred"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at"`
	Comments       []Comment  `json:"comments"`
	Answers        []Comment  `json:"answers"`
}

type File struct {
	ID        string    `json:"id"`
	Filename  string    `json:"filename"`
	Extension string    `json:"extension"`
	UserID    int64     `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

// Lesson is a lesson as the authenticated user sees it. Progress fields
// (Status, SubmittedAt) and the Effective* dates describe that user only.
type Lesson struct {
	ID       int64  `json:"id"`
	CourseID int64  `json:"course_id"`
	ModuleID *int64 `json:"module_id"`
	Title    string `json:"title"`
	// Type is the lesson's editor format, such as "general" or "python".
	Type string `json:"type"`
	// Kind is "content" for read-only lessons and "attempt" for lessons the
	// user attempts and submits.
	Kind string `json:"kind"`
	// State is the lesson's schedule state, such as "scheduled", "active" or "ended".
	State string `json:"state"`
	// Status is the user's progress: "unattempted", "attempted" or "completed".
	Status          string `json:"status"`
	IsHidden        bool   `json:"is_hidden"`
	IsUnlisted      bool   `json:"is_unlisted"`
	LateSubmissions bool   `json:"late_submissions"`
	// AvailableAt, DueAt and LockedAt are the course-wide dates. A nil date is unset.
	AvailableAt *time.Time `json:"available_at"`
	DueAt       *time.Time `json:"due_at"`
	LockedAt    *time.Time `json:"locked_at"`
	// The Effective* dates include overrides for the user, such as extensions.
	EffectiveAvailableAt *time.Time `json:"effective_available_at"`
	EffectiveDueAt       *time.Time `json:"effective_due_at"`
	EffectiveLockedAt    *time.Time `json:"effective_locked_at"`
	SubmittedAt          *time.Time `json:"submitted_at"`
	Slides               []Slide    `json:"slides"`
}

// LessonModule is a group of lessons as staff arrange them, such as "Week 3".
type LessonModule struct {
	ID       int64  `json:"id"`
	CourseID int64  `json:"course_id"`
	Name     string `json:"name"`
}

// LessonList is a course's lessons and the modules they belong to.
type LessonList struct {
	Lessons []Lesson       `json:"lessons"`
	Modules []LessonModule `json:"modules"`
}

type Slide struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Type  string `json:"type"`
	// Status is the user's progress on the slide, such as "completed".
	Status string `json:"status"`
}
