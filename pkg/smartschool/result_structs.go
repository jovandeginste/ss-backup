package smartschool

import "time"

type SmartSchoolResult struct {
	Identifier       string         `json:"identifier,omitempty"`
	Type             string         `json:"type,omitempty"`
	Name             string         `json:"name,omitempty"`
	Graphic          Graphic        `json:"graphic,omitempty"`
	Date             time.Time      `json:"date,omitempty"`
	GradebookOwner   GradebookOwner `json:"gradebookOwner,omitempty"`
	Component        Component      `json:"component,omitempty"`
	Courses          []Courses      `json:"courses,omitempty"`
	Period           Period         `json:"period,omitempty"`
	Feedback         []any          `json:"feedback,omitempty"`
	Feedbacks        []any          `json:"feedbacks,omitempty"`
	AvailabilityDate time.Time      `json:"availabilityDate,omitempty"`
	IsPublished      bool           `json:"isPublished,omitempty"`
	DoesCount        bool           `json:"doesCount,omitempty"`
	Details          Details        `json:"details,omitempty"`
}
type Graphic struct {
	Type        string `json:"type,omitempty"`
	Color       string `json:"color,omitempty"`
	Value       any    `json:"value,omitempty"`
	Description string `json:"description,omitempty"`
}
type GradebookOwner struct {
	ID          string      `json:"id,omitempty"`
	PictureHash string      `json:"pictureHash,omitempty"`
	PictureURL  string      `json:"pictureUrl,omitempty"`
	Description Description `json:"description,omitempty"`
	Name        Name        `json:"name,omitempty"`
	Sort        string      `json:"sort,omitempty"`
	Deleted     bool        `json:"deleted,omitempty"`
}
type Component struct {
	ID           int    `json:"id,omitempty"`
	Name         string `json:"name,omitempty"`
	Abbreviation string `json:"abbreviation,omitempty"`
}
type Teachers struct {
	ID          string      `json:"id,omitempty"`
	PictureHash string      `json:"pictureHash,omitempty"`
	PictureURL  string      `json:"pictureUrl,omitempty"`
	Description Description `json:"description,omitempty"`
	Name        Name        `json:"name,omitempty"`
	Sort        string      `json:"sort,omitempty"`
	Deleted     bool        `json:"deleted,omitempty"`
}
type Class struct {
	Identifier string `json:"identifier,omitempty"`
	ID         int    `json:"id,omitempty"`
	PlatformID int    `json:"platformId,omitempty"`
	Name       string `json:"name,omitempty"`
	Type       string `json:"type,omitempty"`
	Icon       string `json:"icon,omitempty"`
}
type DateRange struct {
	Start time.Time `json:"start,omitempty"`
	End   time.Time `json:"end,omitempty"`
}
type SkoreWorkYear struct {
	ID        int       `json:"id,omitempty"`
	DateRange DateRange `json:"dateRange,omitempty"`
}
type Courses struct {
	ID             int           `json:"id,omitempty"`
	Name           string        `json:"name,omitempty"`
	Graphic        Graphic       `json:"graphic,omitempty"`
	Teachers       []Teachers    `json:"teachers,omitempty"`
	Class          Class         `json:"class,omitempty"`
	SkoreClassID   int           `json:"skoreClassId,omitempty"`
	ParentCourseID int           `json:"parentCourseId,omitempty"`
	SkoreWorkYear  SkoreWorkYear `json:"skoreWorkYear,omitempty"`
}
type Period struct {
	ID            int           `json:"id,omitempty"`
	Name          string        `json:"name,omitempty"`
	Icon          string        `json:"icon,omitempty"`
	Class         Class         `json:"class,omitempty"`
	SkoreWorkYear SkoreWorkYear `json:"skoreWorkYear,omitempty"`
	IsActive      bool          `json:"isActive,omitempty"`
}

type UserChanged struct {
	ID          string      `json:"id,omitempty"`
	PictureHash string      `json:"pictureHash,omitempty"`
	PictureURL  string      `json:"pictureUrl,omitempty"`
	Description Description `json:"description,omitempty"`
	Name        Name        `json:"name,omitempty"`
	Sort        string      `json:"sort,omitempty"`
	Deleted     bool        `json:"deleted,omitempty"`
}
type Details struct {
	CentralTendencies []any       `json:"centralTendencies,omitempty"`
	Class             Class       `json:"class,omitempty"`
	Teachers          []Teachers  `json:"teachers,omitempty"`
	DateChanged       time.Time   `json:"dateChanged,omitempty"`
	UserChanged       UserChanged `json:"userChanged,omitempty"`
}
