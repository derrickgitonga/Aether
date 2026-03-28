package api

import (
	"aether/internal/usecase"
	"github.com/gin-gonic/gin"
	"net/http"
)

type APIHandler struct {
	uc *usecase.InfrastructureUseCase
}

func NewAPIHandler(uc *usecase.InfrastructureUseCase) *APIHandler {
	return &APIHandler{uc: uc}
}

func (h *APIHandler) RegisterRoutes(router *gin.Engine) {
	router.POST("/provision", h.Provision)
	router.GET("/jobs/:id", h.GetJob)
	router.GET("/jobs", h.ListJobs)
}

func (h *APIHandler) Provision(c *gin.Context) {
	var req struct {
		ProjectName string `json:"project_name" binding:"required"`
		Region      string `json:"region" binding:"required"`
		InstanceSize string `json:"instance_size" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	job, err := h.uc.Provision(c.Request.Context(), req.ProjectName, req.Region, req.InstanceSize)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, job)
}

func (h *APIHandler) GetJob(c *gin.Context) {
	id := c.Param("id")
	job, err := h.uc.GetJob(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}

	c.JSON(http.StatusOK, job)
}

func (h *APIHandler) ListJobs(c *gin.Context) {
	jobs, err := h.uc.ListJobs(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, jobs)
}
