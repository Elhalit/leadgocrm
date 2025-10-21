package handlers

import (
    "errors"
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
    "leadgo/backend/internal/models"
    "leadgo/backend/internal/repository"
    "leadgo/backend/internal/services"
)

// WebhookHandler handles incoming webhook events.
type WebhookHandler struct {
    leadSvc     *services.LeadService
    projectRepo *repository.ProjectRepository
    assignmentSvc *services.AssignmentService
}

// NewWebhookHandler constructs a WebhookHandler.
func NewWebhookHandler(leadSvc *services.LeadService, projectRepo *repository.ProjectRepository, assignmentSvc *services.AssignmentService) *WebhookHandler {
    return &WebhookHandler{leadSvc: leadSvc, projectRepo: projectRepo, assignmentSvc: assignmentSvc}
}

// HandleZapierWebhook processes a Zapier Tables payload and creates a Lead.
func (h *WebhookHandler) HandleZapierWebhook(c *gin.Context) {
    var dto ZapierLeadDTO
    if err := c.ShouldBindJSON(&dto); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // ProjeAdi (project name) is required to resolve ProjectID
    if strings.TrimSpace(dto.ProjeAdi) == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "ProjeAdi (project name) is required"})
        return
    }

    // Idempotency: if ZapierRecordID provided, check for existing lead
    if strings.TrimSpace(dto.ZapierRecordID) != "" {
        if existing, err := h.leadSvc.FindByZapierRecordID(dto.ZapierRecordID); err == nil {
            // If existing is unassigned, try to assign now
            if existing.AssignedPersonnelID == nil && h.assignmentSvc != nil {
                if assigned, err := h.assignmentSvc.AssignLead(existing); err == nil {
                    c.JSON(http.StatusOK, assigned)
                    return
                }
            }
            // Already exists - return existing lead (idempotent)
            c.JSON(http.StatusOK, existing)
            return
        } else if !errors.Is(err, gorm.ErrRecordNotFound) {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to check existing lead"})
            return
        }
    }

    // Resolve project by name; create if not exists
    var projectID uint
    if dto.ProjeAdi != "" {
        proj, err := h.projectRepo.FindByName(dto.ProjeAdi)
        if err != nil {
            if errors.Is(err, gorm.ErrRecordNotFound) {
                // create project
                p, err := h.projectRepo.Create(&models.Project{Name: dto.ProjeAdi})
                if err != nil {
                    c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create project"})
                    return
                }
                projectID = p.ID
            } else {
                c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to lookup project"})
                return
            }
        } else {
            projectID = proj.ID
        }
    }

    lead := &models.Lead{
        ZapierRecordID: dto.ZapierRecordID,
        NameSurname:    dto.NameSurname,
        PhoneNumber:    dto.PhoneNumber,
        Email:          dto.Email,
        LeadType:       dto.LeadType,
        CampaignName:   dto.CampaignName,
        Adset:          dto.Adset,
        ProjectID:      projectID,
    }

    created, err := h.leadSvc.CreateLead(lead)
    if err != nil {
        // If a lead with the same ZapierRecordID was inserted concurrently,
        // attempt to return the existing lead for idempotency.
        if strings.TrimSpace(dto.ZapierRecordID) != "" {
            if existing, findErr := h.leadSvc.FindByZapierRecordID(dto.ZapierRecordID); findErr == nil {
                c.JSON(http.StatusOK, existing)
                return
            }
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    // After creation, attempt to assign immediately using assignment service
    if h.assignmentSvc != nil {
        if assigned, err := h.assignmentSvc.AssignLead(created); err == nil {
            c.JSON(http.StatusCreated, assigned)
            return
        }
        // if assignment failed, still return created lead
    }

    c.JSON(http.StatusCreated, created)
}
