package repository

import (
    "leadgo/backend/internal/models"

    "gorm.io/gorm"
)

// ProjectRepository handles DB operations for projects.
type ProjectRepository struct {
    db *gorm.DB
}

// NewProjectRepository creates a new ProjectRepository.
func NewProjectRepository(db *gorm.DB) *ProjectRepository {
    return &ProjectRepository{db: db}
}

// FindByName finds a project by its name.
func (r *ProjectRepository) FindByName(name string) (*models.Project, error) {
    var p models.Project
    // Use case-insensitive lookup to be more forgiving for Zapier payloads
    if err := r.db.Where("LOWER(name) = LOWER(?)", name).First(&p).Error; err != nil {
        return nil, err
    }
    return &p, nil
}

// Create inserts a new project and returns it.
func (r *ProjectRepository) Create(p *models.Project) (*models.Project, error) {
    if err := r.db.Create(p).Error; err != nil {
        return nil, err
    }
    return p, nil
}

// GetAll returns all projects ordered by name.
func (r *ProjectRepository) GetAll() ([]models.Project, error) {
    var projects []models.Project
    if err := r.db.Order("name asc").Find(&projects).Error; err != nil {
        return nil, err
    }
    return projects, nil
}
