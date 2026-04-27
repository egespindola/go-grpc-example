package database

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type Category struct {
	db          *sql.DB
	ID          string
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewCategory(db *sql.DB) *Category {
	return &Category{
		db: db,
	}
}

func (c *Category) CreateCategory(name string, description string) (*Category, error) {
	id := uuid.New().String()

	query := `
		INSERT INTO category (id, name, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, description, created_at, updated_at
	`

	var category = &Category{
		ID:          id,
		Name:        name,
		Description: description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := c.db.QueryRow(query, category.ID, category.Name, category.Description, category.CreatedAt, category.UpdatedAt).Scan(&category.ID, &category.Name, &category.Description, &category.CreatedAt, &category.UpdatedAt)
	return category, err
}

func (c *Category) GetCategories() ([]*Category, error) {
	query := `
		SELECT id, name, description, created_at, updated_at
		FROM category
		ORDER BY name ASC
	`

	rows, err := c.db.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var categories []*Category
	for rows.Next() {
		var category = &Category{}
		err = rows.Scan(&category.ID, &category.Name, &category.Description, &category.CreatedAt, &category.UpdatedAt)
		if err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, nil
}

func (c *Category) GetByID(id string) (*Category, error) {
	query := `
		SELECT id, name, description, created_at, updated_at
		FROM category
		WHERE id = $1
	`
	var category = &Category{}
	err := c.db.QueryRow(query, id).Scan(&category.ID, &category.Name, &category.Description, &category.CreatedAt, &category.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return category, nil
}

// GetByCourseID gets a category by its course ID.
func (c *Category) GetByCourseID(courseID string) (*Category, error) {
	query := `
		SELECT category.id, category.name, category.description, category.created_at, category.updated_at
		FROM category
		INNER JOIN course ON category.id = course.category_id
		WHERE course.id = $1
	`
	var category = &Category{}
	err := c.db.QueryRow(query, courseID).Scan(&category.ID, &category.Name, &category.Description, &category.CreatedAt, &category.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return category, nil
}
