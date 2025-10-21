package services

import (
    "leadgo/backend/internal/models"
    "leadgo/backend/internal/repository"
)

// LeadService contains business logic for Lead entities.
type LeadService struct {
    repo        *repository.LeadRepository
    historyRepo *repository.LeadHistoryRepository
}

// NewLeadService creates a new LeadService backed by the provided repositories.
func NewLeadService(repo *repository.LeadRepository, historyRepo *repository.LeadHistoryRepository) *LeadService {
    return &LeadService{repo: repo, historyRepo: historyRepo}
}

// CreateLead creates a new lead using the repository. Business logic such as
// validation or side-effects can be added here later.
func (s *LeadService) CreateLead(lead *models.Lead) (*models.Lead, error) {
    return s.repo.CreateLead(lead)
}

// GetLeads returns all leads via the repository.
func (s *LeadService) GetLeads() ([]models.Lead, error) {
    return s.repo.GetLeads()
}

// GetLeadsPaginated returns a page of leads and the total count matching filters.
func (s *LeadService) GetLeadsPaginated(page int, pageSize int, assignedPersonnelID *uint, sortBy string, sortOrder string, search string) ([]models.Lead, int64, error) {
    return s.repo.GetLeadsPaginated(page, pageSize, assignedPersonnelID, sortBy, sortOrder, search)
}

// GetStatusDistribution returns aggregated counts per status.
func (s *LeadService) GetStatusDistribution() ([]map[string]interface{}, error) {
    // Delegate to repository
    res, err := s.repo.GetStatusDistribution()
    if err != nil {
        return nil, err
    }
    // Convert to generic map for handler convenience
    out := make([]map[string]interface{}, 0, len(res))
    for _, r := range res {
        out = append(out, map[string]interface{}{"name": r.Name, "count": r.Count})
    }
    return out, nil
}

// GetLeadFlowOverTime returns time series points aggregated by the given interval.
func (s *LeadService) GetLeadFlowOverTime(interval string) ([]map[string]interface{}, error) {
    res, err := s.repo.GetLeadFlowOverTime(interval)
    if err != nil {
        return nil, err
    }
    out := make([]map[string]interface{}, 0, len(res))
    for _, p := range res {
        out = append(out, map[string]interface{}{"date": p.Date, "count": p.Count})
    }
    return out, nil
}

// GetLeadByID returns a single lead by ID via the repository.
func (s *LeadService) GetLeadByID(id uint) (*models.Lead, error) {
    return s.repo.GetLeadByID(id)
}

// UpdateLead applies updates to a lead and returns the updated entity.
func (s *LeadService) UpdateLead(lead *models.Lead) (*models.Lead, error) {
    // Fetch current state from DB to compare
    prev, err := s.repo.GetLeadByID(lead.ID)
    if err != nil {
        return nil, err
    }

    // Determine if important fields changed
    statusChanged := !uintPtrEqual(prev.StatusID, lead.StatusID)
    assignedChanged := !uintPtrEqual(prev.AssignedPersonnelID, lead.AssignedPersonnelID)

    // If changes detected, record history
    if statusChanged || assignedChanged {
        history := &models.LeadHistory{
            LeadID:                 lead.ID,
            OldStatusID:            prev.StatusID,
            NewStatusID:            lead.StatusID,
            OldAssignedPersonnelID: prev.AssignedPersonnelID,
            NewAssignedPersonnelID: lead.AssignedPersonnelID,
            ChangedBy:              "system",
        }
        if err := s.historyRepo.Create(history); err != nil {
            return nil, err
        }
    }

    return s.repo.UpdateLead(lead)
}

// uintPtrEqual compares two *uint pointers for equality.
func uintPtrEqual(a, b *uint) bool {
    if a == nil && b == nil {
        return true
    }
    if a == nil || b == nil {
        return false
    }
    return *a == *b
}

// GetHistoryByLeadID returns the audit history for a given lead.
func (s *LeadService) GetHistoryByLeadID(leadID uint) ([]models.LeadHistory, error) {
    return s.historyRepo.GetHistoryByLeadID(leadID)
}

// FindByZapierRecordID returns a lead by its Zapier record id, if present.
func (s *LeadService) FindByZapierRecordID(zid string) (*models.Lead, error) {
    return s.repo.FindByZapierRecordID(zid)
}
