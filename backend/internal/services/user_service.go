package services

import (
    "leadgo/backend/internal/models"
    "leadgo/backend/internal/repository"
)

// UserService provides business operations for users.
type UserService struct {
    repo *repository.UserRepository
}

// NewUserService creates a new UserService.
func NewUserService(repo *repository.UserRepository) *UserService {
    return &UserService{repo: repo}
}

// CreateUser delegates to the repository.
func (s *UserService) CreateUser(u *models.User) (*models.User, error) {
    return s.repo.Create(u)
}

// GetUsers returns all users.
func (s *UserService) GetUsers() ([]models.User, error) {
    return s.repo.GetAll()
}

// GetUserByID returns a user by ID.
func (s *UserService) GetUserByID(id uint) (*models.User, error) {
    return s.repo.GetByID(id)
}

// UpdateUser updates the user.
func (s *UserService) UpdateUser(u *models.User) (*models.User, error) {
    return s.repo.Update(u)
}

// DeleteUser deletes a user by ID.
func (s *UserService) DeleteUser(id uint) error {
    return s.repo.Delete(id)
}

// CountUsers returns the total number of users.
func (s *UserService) CountUsers() (int64, error) {
    return s.repo.Count()
}
