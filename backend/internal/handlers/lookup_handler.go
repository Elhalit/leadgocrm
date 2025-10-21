package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "leadgo/backend/internal/repository"
)

type LookupHandler struct {
    projectRepo   *repository.ProjectRepository
    personnelRepo *repository.PersonnelRepository
}

func NewLookupHandler(pr *repository.ProjectRepository, per *repository.PersonnelRepository) *LookupHandler {
    return &LookupHandler{projectRepo: pr, personnelRepo: per}
}

func (h *LookupHandler) GetProjects(c *gin.Context) {
    list, err := h.projectRepo.GetAll()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, list)
}

func (h *LookupHandler) GetPersonnel(c *gin.Context) {
    list, err := h.personnelRepo.GetAll()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, list)
}
