package repository

import (
    "leadgo/backend/internal/models"

    "gorm.io/gorm"
)

// LeadHistoryRepository handles DB operations for LeadHistory records.
type LeadHistoryRepository struct {
    db *gorm.DB
}

// NewLeadHistoryRepository creates a new LeadHistoryRepository.
func NewLeadHistoryRepository(db *gorm.DB) *LeadHistoryRepository {
    return &LeadHistoryRepository{db: db}
}

// Create inserts a new LeadHistory record into the database.
func (r *LeadHistoryRepository) Create(h *models.LeadHistory) error {
    return r.db.Create(h).Error
}

// GetHistoryByLeadID returns all LeadHistory records for a given lead ordered by timestamp descending.
func (r *LeadHistoryRepository) GetHistoryByLeadID(leadID uint) ([]models.LeadHistory, error) {
    var histories []models.LeadHistory
    if err := r.db.Where("lead_id = ?", leadID).
        Preload("OldStatus").Preload("NewStatus").
        Preload("OldAssignedPersonnel").Preload("NewAssignedPersonnel").
        Order("timestamp desc").Find(&histories).Error; err != nil {
        return nil, err
    }
    return histories, nil
}
