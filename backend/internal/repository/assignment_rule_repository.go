package repository

import (
    "leadgo/backend/internal/models"

    "gorm.io/gorm"
)

// AssignmentRuleRepository handles DB operations for assignment rules.
type AssignmentRuleRepository struct {
    db *gorm.DB
}

// NewAssignmentRuleRepository creates a new repository for assignment rules.
func NewAssignmentRuleRepository(db *gorm.DB) *AssignmentRuleRepository {
    return &AssignmentRuleRepository{db: db}
}

// FindByProjectIDAndLeadType returns active rules for the given project and lead type.
func (r *AssignmentRuleRepository) FindByProjectIDAndLeadType(projectID uint, leadType string) ([]models.AssignmentRule, error) {
    var rules []models.AssignmentRule
    if err := r.db.Where("project_id = ? AND lead_type = ? AND active = true", projectID, leadType).
        Preload("Personnel").Find(&rules).Error; err != nil {
        return nil, err
    }
    return rules, nil
}

// Create inserts a new assignment rule into the database.
func (r *AssignmentRuleRepository) Create(rule *models.AssignmentRule) (*models.AssignmentRule, error) {
    if err := r.db.Create(rule).Error; err != nil {
        return nil, err
    }
    var out models.AssignmentRule
    if err := r.db.Preload("Personnel").Preload("Project").First(&out, rule.ID).Error; err != nil {
        return nil, err
    }
    return &out, nil
}

// GetAll returns all assignment rules with related personnel and project preloaded.
func (r *AssignmentRuleRepository) GetAll() ([]models.AssignmentRule, error) {
    var rules []models.AssignmentRule
    if err := r.db.Preload("Personnel").Preload("Project").Find(&rules).Error; err != nil {
        return nil, err
    }
    return rules, nil
}

// GetByID finds an assignment rule by ID.
func (r *AssignmentRuleRepository) GetByID(id uint) (*models.AssignmentRule, error) {
    var rule models.AssignmentRule
    if err := r.db.Preload("Personnel").Preload("Project").First(&rule, id).Error; err != nil {
        return nil, err
    }
    return &rule, nil
}

// Update saves changes to an assignment rule and returns the updated record.
func (r *AssignmentRuleRepository) Update(rule *models.AssignmentRule) (*models.AssignmentRule, error) {
    if err := r.db.Save(rule).Error; err != nil {
        return nil, err
    }
    return r.GetByID(rule.ID)
}

// Delete removes an assignment rule by ID.
func (r *AssignmentRuleRepository) Delete(id uint) error {
    return r.db.Delete(&models.AssignmentRule{}, id).Error
}
