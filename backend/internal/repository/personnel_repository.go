package repository

import (
    "leadgo/backend/internal/models"

    "gorm.io/gorm"
)

type PersonnelRepository struct {
    db *gorm.DB
}

func NewPersonnelRepository(db *gorm.DB) *PersonnelRepository {
    return &PersonnelRepository{db: db}
}

func (r *PersonnelRepository) GetAll() ([]models.Personnel, error) {
    var list []models.Personnel
    if err := r.db.Order("name asc").Find(&list).Error; err != nil {
        return nil, err
    }
    return list, nil
}
