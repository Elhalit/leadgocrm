package services

import (
    "math/rand"
    "time"

    "leadgo/backend/internal/models"
    "leadgo/backend/internal/repository"
)

// AssignmentService assigns leads to personnel based on rules.
type AssignmentService struct {
    ruleRepo *repository.AssignmentRuleRepository
    leadSvc  *LeadService
}

// NewAssignmentService creates a new AssignmentService
func NewAssignmentService(ruleRepo *repository.AssignmentRuleRepository, leadSvc *LeadService) *AssignmentService {
    return &AssignmentService{ruleRepo: ruleRepo, leadSvc: leadSvc}
}

// AssignLead selects a Personnel based on assignment rules and assigns it to the lead.
func (s *AssignmentService) AssignLead(lead *models.Lead) (*models.Lead, error) {
    if lead == nil {
        return nil, nil
    }
    rules, err := s.ruleRepo.FindByProjectIDAndLeadType(lead.ProjectID, lead.LeadType)
    if err != nil {
        return nil, err
    }
    if len(rules) == 0 {
        // no rules defined; nothing to assign
        return lead, nil
    }

    // Build weighted list
    var total int
    for _, r := range rules {
        if r.DistributionWeight < 1 {
            r.DistributionWeight = 1
        }
        total += r.DistributionWeight
    }
    rand.Seed(time.Now().UnixNano())
    pick := rand.Intn(total)
    var cursor int
    var selected *models.AssignmentRule
    for i := range rules {
        cursor += rules[i].DistributionWeight
        if pick < cursor {
            selected = &rules[i]
            break
        }
    }
    if selected == nil {
        selected = &rules[0]
    }

    // Assign the selected personnel
    lead.AssignedPersonnelID = &selected.PersonnelID
    // Persist via LeadService so that history/audit records are created.
    updated, err := s.leadSvc.UpdateLead(lead)
    if err != nil {
        return nil, err
    }
    return updated, nil
}

// CreateRule creates a new assignment rule.
func (s *AssignmentService) CreateRule(rule *models.AssignmentRule) (*models.AssignmentRule, error) {
    return s.ruleRepo.Create(rule)
}

// GetRules returns all assignment rules.
func (s *AssignmentService) GetRules() ([]models.AssignmentRule, error) {
    return s.ruleRepo.GetAll()
}

// GetRuleByID returns a specific assignment rule.
func (s *AssignmentService) GetRuleByID(id uint) (*models.AssignmentRule, error) {
    return s.ruleRepo.GetByID(id)
}

// UpdateRule updates an existing assignment rule.
func (s *AssignmentService) UpdateRule(rule *models.AssignmentRule) (*models.AssignmentRule, error) {
    return s.ruleRepo.Update(rule)
}

// DeleteRule deletes an assignment rule by ID.
func (s *AssignmentService) DeleteRule(id uint) error {
    return s.ruleRepo.Delete(id)
}
