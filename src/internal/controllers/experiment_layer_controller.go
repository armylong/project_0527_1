package controllers

import (
	"net/http"
	"strconv"
	"pollution-api/src/internal/dto"
	"pollution-api/src/internal/services"
	"github.com/gin-gonic/gin"
)

type ExperimentLayerController struct {
	service *services.ExperimentLayerService
}

func NewExperimentLayerController(service *services.ExperimentLayerService) *ExperimentLayerController {
	return &ExperimentLayerController{service: service}
}

func (c *ExperimentLayerController) Create(ctx *gin.Context) {
	var req dto.CreateExperimentLayerRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request", Message: err.Error()})
		return
	}

	layer, err := c.service.Create(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to create layer", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, layer)
}

func (c *ExperimentLayerController) GetByID(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid ID", Message: err.Error()})
		return
	}

	layer, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "Layer not found", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, layer)
}

func (c *ExperimentLayerController) GetAll(ctx *gin.Context) {
	layers, err := c.service.GetAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to get layers", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, layers)
}

func (c *ExperimentLayerController) Update(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid ID", Message: err.Error()})
		return
	}

	var req dto.UpdateExperimentLayerRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request", Message: err.Error()})
		return
	}

	layer, err := c.service.Update(id, &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to update layer", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, layer)
}

func (c *ExperimentLayerController) Delete(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid ID", Message: err.Error()})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to delete layer", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse{Message: "Layer deleted successfully"})
}
