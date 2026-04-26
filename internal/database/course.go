package database

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type Course struct {
	db          *sql.DB
	ID          string
	Name        string
	Description string
	CategoryID  string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewCourse(db *sql.DB) *Course {
	return &Course{
		db: db,
	}
}

func (c *Course) CreateCourse(name string, description string, categoryID string) (*Course, error) {
	id := uuid.New().String()

	query := `
		INSERT INTO course (id, name, description, category_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, name, description, category_id, created_at, updated_at
	`

	var course = &Course{
		ID:          id,
		Name:        name,
		Description: description,
		CategoryID:  categoryID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := c.db.QueryRow(query, course.ID, course.Name, course.Description, course.CategoryID, course.CreatedAt, course.UpdatedAt).Scan(&course.ID, &course.Name, &course.Description, &course.CategoryID, &course.CreatedAt, &course.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return course, nil
}

func (c *Course) GetCourses() ([]*Course, error) {
	query := `
		SELECT id, name, description, category_id, created_at, updated_at
		FROM course 
		ORDER BY name ASC
	`
	rows, err := c.db.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var courses []*Course
	for rows.Next() {
		var course = &Course{}

		err = rows.Scan(&course.ID, &course.Name, &course.Description, &course.CategoryID, &course.CreatedAt, &course.UpdatedAt)
		if err != nil {
			return nil, err
		}
		courses = append(courses, course)
	}
	return courses, nil
}

func (c *Course) GetCoursesByCategoryID(categoryID string) ([]*Course, error) {
	query := `
		SELECT id, name, description, category_id, created_at, updated_at
		FROM course
		WHERE category_id = $1
		ORDER BY name ASC
	`
	rows, err := c.db.Query(query, categoryID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var courses []*Course
	for rows.Next() {
		var course = &Course{}
		err = rows.Scan(&course.ID, &course.Name, &course.Description, &course.CategoryID, &course.CreatedAt, &course.UpdatedAt)
		if err != nil {
			return nil, err
		}
		courses = append(courses, course)
	}
	return courses, nil
}
