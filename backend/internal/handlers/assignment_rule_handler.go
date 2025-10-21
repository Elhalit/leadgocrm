package handlers

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
    "leadgo/backend/internal/models"
    "leadgo/backend/internal/services"
)

// AssignmentRuleHandler exposes CRUD operations for assignment rules.
type AssignmentRuleHandler struct {
    svc *services.AssignmentService
}

// NewAssignmentRuleHandler constructs an AssignmentRuleHandler.
func NewAssignmentRuleHandler(svc *services.AssignmentService) *AssignmentRuleHandler {
    return &AssignmentRuleHandler{svc: svc}
}

// CreateRule handles POST /api/v1/assignment-rules
func (h *AssignmentRuleHandler) CreateRule(c *gin.Context) {
    var in models.AssignmentRule
    if err := c.ShouldBindJSON(&in); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    // Basic validation
    if in.ProjectID == 0 || in.PersonnelID == 0 || in.LeadType == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "project_id, personnel_id and lead_type are required"})
        return
    }
    created, err := h.svc.CreateRule(&in)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, created)
}

// GetRules handles GET /api/v1/assignment-rules
func (h *AssignmentRuleHandler) GetRules(c *gin.Context) {
    rules, err := h.svc.GetRules()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, rules)
}

// GetRuleByID handles GET /api/v1/assignment-rules/:id
func (h *AssignmentRuleHandler) GetRuleByID(c *gin.Context) {
    idParam := c.Param("id")
    id, err := strconv.ParseUint(idParam, 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
        return
    }
    rule, err := h.svc.GetRuleByID(uint(id))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, rule)
}

// UpdateRule handles PUT /api/v1/assignment-rules/:id
func (h *AssignmentRuleHandler) UpdateRule(c *gin.Context) {
    idParam := c.Param("id")
    id, err := strconv.ParseUint(idParam, 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
        return
    }
    var in models.AssignmentRule
    if err := c.ShouldBindJSON(&in); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    in.ID = uint(id)
    // Basic validation
    if in.ProjectID == 0 || in.PersonnelID == 0 || in.LeadType == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "project_id, personnel_id and lead_type are required"})
        return
    }
    updated, err := h.svc.UpdateRule(&in)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, updated)
}

// DeleteRule handles DELETE /api/v1/assignment-rules/:id
func (h *AssignmentRuleHandler) DeleteRule(c *gin.Context) {
    idParam := c.Param("id")
    id, err := strconv.ParseUint(idParam, 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
        return
    }
    if err := h.svc.DeleteRule(uint(id)); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.Status(http.StatusNoContent)
}
