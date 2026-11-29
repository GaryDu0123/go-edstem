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

type Lesson struct {
	ID       int64      `json:"id"`
	CourseID int64      `json:"course_id"`
	ModuleID *int64     `json:"module_id"`
	Title    string     `json:"title"`
	Type     string     `json:"type"`
	DueAt    *time.Time `json:"due_at"`
	Slides   []Slide    `json:"slides"`
}
type Slide struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Type  string `json:"type"`
}
