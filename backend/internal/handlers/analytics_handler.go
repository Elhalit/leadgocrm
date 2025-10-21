package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "leadgo/backend/internal/services"
)

// AnalyticsHandler provides endpoints for aggregated data.
type AnalyticsHandler struct {
    svc *services.LeadService
}

func NewAnalyticsHandler(svc *services.LeadService) *AnalyticsHandler {
    return &AnalyticsHandler{svc: svc}
}

// GetStatusDistribution handles GET /api/v1/analytics/status-distribution
func (h *AnalyticsHandler) GetStatusDistribution(c *gin.Context) {
    res, err := h.svc.GetStatusDistribution()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, res)
}

// GetLeadFlowOverTime handles GET /api/v1/analytics/lead-flow-over-time
// Accepts optional query param 'interval' = day|week|month
func (h *AnalyticsHandler) GetLeadFlowOverTime(c *gin.Context) {
    interval := c.DefaultQuery("interval", "day")
    res, err := h.svc.GetLeadFlowOverTime(interval)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, res)
}
