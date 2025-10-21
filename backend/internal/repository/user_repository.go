package repository

import (
    "leadgo/backend/internal/models"

    "gorm.io/gorm"
)

// UserRepository handles DB operations for User entities.
type UserRepository struct {
    db *gorm.DB
}

// NewUserRepository creates a new UserRepository.
func NewUserRepository(db *gorm.DB) *UserRepository {
    return &UserRepository{db: db}
}

// Create creates a new user record.
func (r *UserRepository) Create(u *models.User) (*models.User, error) {
    if err := r.db.Create(u).Error; err != nil {
        return nil, err
    }
    return u, nil
}

// FindByUsername finds a user by username.
func (r *UserRepository) FindByUsername(username string) (*models.User, error) {
    var u models.User
    if err := r.db.Where("username = ?", username).First(&u).Error; err != nil {
        return nil, err
    }
    return &u, nil
}

// GetByID returns a user by ID.
func (r *UserRepository) GetByID(id uint) (*models.User, error) {
    var u models.User
    if err := r.db.First(&u, id).Error; err != nil {
        return nil, err
    }
    return &u, nil
}

// GetAll returns all users.
func (r *UserRepository) GetAll() ([]models.User, error) {
    var users []models.User
    if err := r.db.Find(&users).Error; err != nil {
        return nil, err
    }
    return users, nil
}

// Update saves changes to a user record.
func (r *UserRepository) Update(u *models.User) (*models.User, error) {
    if err := r.db.Save(u).Error; err != nil {
        return nil, err
    }
    return u, nil
}

// Delete removes a user by ID.
func (r *UserRepository) Delete(id uint) error {
    return r.db.Delete(&models.User{}, id).Error
}

// Count returns the number of users in the database.
func (r *UserRepository) Count() (int64, error) {
    var c int64
    if err := r.db.Model(&models.User{}).Count(&c).Error; err != nil {
        return 0, err
    }
    return c, nil
}
