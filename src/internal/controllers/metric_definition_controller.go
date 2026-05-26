package controllers

import (
	"net/http"
	"strconv"
	"pollution-api/src/internal/dto"
	"pollution-api/src/internal/services"
	"github.com/gin-gonic/gin"
)

type MetricDefinitionController struct {
	service *services.MetricDefinitionService
}

func NewMetricDefinitionController(service *services.MetricDefinitionService) *MetricDefinitionController {
	return &MetricDefinitionController{service: service}
}

func (c *MetricDefinitionController) Create(ctx *gin.Context) {
	var req dto.CreateMetricDefinitionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request", Message: err.Error()})
		return
	}

	metric, err := c.service.Create(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to create metric", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, metric)
}

func (c *MetricDefinitionController) GetByID(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid ID", Message: err.Error()})
		return
	}

	metric, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "Metric not found", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, metric)
}

func (c *MetricDefinitionController) GetAll(ctx *gin.Context) {
	metrics, err := c.service.GetAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to get metrics", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, metrics)
}

func (c *MetricDefinitionController) Delete(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid ID", Message: err.Error()})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to delete metric", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse{Message: "Metric deleted successfully"})
}
