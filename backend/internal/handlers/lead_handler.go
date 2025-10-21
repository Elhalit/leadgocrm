package handlers

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
    "leadgo/backend/internal/models"
    "leadgo/backend/internal/services"
)

// LeadHandler handles HTTP requests for leads.
type LeadHandler struct {
    svc *services.LeadService
}

// NewLeadHandler constructs a LeadHandler.
func NewLeadHandler(svc *services.LeadService) *LeadHandler {
    return &LeadHandler{svc: svc}
}

// CreateLead handles POST /api/v1/leads
func (h *LeadHandler) CreateLead(c *gin.Context) {
    var in models.Lead
    if err := c.ShouldBindJSON(&in); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    created, err := h.svc.CreateLead(&in)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, created)
}

// GetLeads handles GET /api/v1/leads
func (h *LeadHandler) GetLeads(c *gin.Context) {
    // Parse pagination and filter params
    pageParam := c.DefaultQuery("page", "1")
    pageSizeParam := c.DefaultQuery("pageSize", "10")
    assignedParam := c.Query("assignedPersonnelID")

    page, err := strconv.Atoi(pageParam)
    if err != nil || page < 1 {
        page = 1
    }
    pageSize, err := strconv.Atoi(pageSizeParam)
    if err != nil || pageSize < 1 {
        pageSize = 10
    }

    var assignedID *uint = nil
    if assignedParam != "" {
        if v, err := strconv.ParseUint(assignedParam, 10, 64); err == nil {
            uid := uint(v)
            assignedID = &uid
        }
    }

    sortBy := c.DefaultQuery("sortBy", "created_at")
    sortOrder := c.DefaultQuery("sortOrder", "desc")
    search := c.DefaultQuery("search", "")

    leads, total, err := h.svc.GetLeadsPaginated(page, pageSize, assignedID, sortBy, sortOrder, search)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    totalPages := 0
    if total > 0 {
        totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
    }

    c.JSON(http.StatusOK, gin.H{
        "data": leads,
        "pagination": gin.H{
            "totalRecords": total,
            "currentPage": page,
            "pageSize": pageSize,
            "totalPages": totalPages,
        },
    })
}

// GetLeadByID handles GET /api/v1/leads/:id
func (h *LeadHandler) GetLeadByID(c *gin.Context) {
    idParam := c.Param("id")
    var id uint64
    var err error
    if id, err = parseUintParam(idParam); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id parameter"})
        return
    }

    lead, err := h.svc.GetLeadByID(uint(id))
    if err != nil {
        if err == gorm.ErrRecordNotFound {
            c.JSON(http.StatusNotFound, gin.H{"error": "lead not found"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, lead)
}

// UpdateLead handles PUT /api/v1/leads/:id
func (h *LeadHandler) UpdateLead(c *gin.Context) {
    idParam := c.Param("id")
    id, err := parseUintParam(idParam)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id parameter"})
        return
    }

    // Fetch existing lead
    existing, err := h.svc.GetLeadByID(uint(id))
    if err != nil {
        if err == gorm.ErrRecordNotFound {
            c.JSON(http.StatusNotFound, gin.H{"error": "lead not found"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    // Bind incoming JSON into a map to support partial updates
    var body map[string]interface{}
    if err := c.ShouldBindJSON(&body); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Helper to set uint pointer fields
    setUintPointer := func(field string, dest **uint) {
        if v, ok := body[field]; ok {
            if v == nil {
                *dest = nil
                return
            }
            switch vv := v.(type) {
            case float64:
                u := uint(vv)
                *dest = &u
            case int:
                u := uint(vv)
                *dest = &u
            case int64:
                u := uint(vv)
                *dest = &u
            }
        }
    }

    // Map string fields if provided
    if v, ok := body["zapier_record_id"]; ok {
        if s, ok := v.(string); ok {
            existing.ZapierRecordID = s
        }
    }
    if v, ok := body["name_surname"]; ok {
        if s, ok := v.(string); ok {
            existing.NameSurname = s
        }
    }
    if v, ok := body["phone_number"]; ok {
        if s, ok := v.(string); ok {
            existing.PhoneNumber = s
        }
    }
    if v, ok := body["email"]; ok {
        if s, ok := v.(string); ok {
            existing.Email = s
        }
    }
    if v, ok := body["lead_type"]; ok {
        if s, ok := v.(string); ok {
            existing.LeadType = s
        }
    }
    if v, ok := body["campaign_name"]; ok {
        if s, ok := v.(string); ok {
            existing.CampaignName = s
        }
    }
    if v, ok := body["adset"]; ok {
        if s, ok := v.(string); ok {
            existing.Adset = s
        }
    }

    // ProjectID (non-nullable uint)
    if v, ok := body["project_id"]; ok {
        switch vv := v.(type) {
        case float64:
            existing.ProjectID = uint(vv)
        case int:
            existing.ProjectID = uint(vv)
        case int64:
            existing.ProjectID = uint(vv)
        }
    }

    // AssignedPersonnelID (nullable)
    setUintPointer("assigned_personnel_id", &existing.AssignedPersonnelID)

    // StatusID (nullable)
    setUintPointer("status_id", &existing.StatusID)

    // Update relation pointers so GORM does not overwrite the FK values
    if v, ok := body["assigned_personnel_id"]; ok {
        if v == nil {
            existing.AssignedPersonnel = nil
        } else {
            switch vv := v.(type) {
            case float64:
                existing.AssignedPersonnel = &models.Personnel{ID: uint(vv)}
            case int:
                existing.AssignedPersonnel = &models.Personnel{ID: uint(vv)}
            case int64:
                existing.AssignedPersonnel = &models.Personnel{ID: uint(vv)}
            }
        }
    }

    if v, ok := body["status_id"]; ok {
        if v == nil {
            existing.Status = nil
        } else {
            switch vv := v.(type) {
            case float64:
                existing.Status = &models.LeadStatus{ID: uint(vv)}
            case int:
                existing.Status = &models.LeadStatus{ID: uint(vv)}
            case int64:
                existing.Status = &models.LeadStatus{ID: uint(vv)}
            }
        }
    }

    // Persist updates
    updated, err := h.svc.UpdateLead(existing)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, updated)
}

// GetLeadHistory handles GET /api/v1/leads/:id/history
func (h *LeadHandler) GetLeadHistory(c *gin.Context) {
    idParam := c.Param("id")
    id, err := parseUintParam(idParam)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id parameter"})
        return
    }

    history, err := h.svc.GetHistoryByLeadID(uint(id))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, history)
}

// parseUintParam is a small helper to parse a string param into uint64
func parseUintParam(s string) (uint64, error) {
    return strconv.ParseUint(s, 10, 64)
}
