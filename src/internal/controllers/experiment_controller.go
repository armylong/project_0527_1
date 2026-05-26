package controllers

import (
	"net/http"
	"strconv"
	"pollution-api/src/internal/dto"
	"pollution-api/src/internal/services"
	"github.com/gin-gonic/gin"
)

type ExperimentController struct {
	service *services.ExperimentService
}

func NewExperimentController(service *services.ExperimentService) *ExperimentController {
	return &ExperimentController{service: service}
}

func (c *ExperimentController) Create(ctx *gin.Context) {
	var req dto.CreateExperimentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request", Message: err.Error()})
		return
	}

	exp, err := c.service.Create(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to create experiment", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, exp)
}

func (c *ExperimentController) GetByID(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid ID", Message: err.Error()})
		return
	}

	exp, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "Experiment not found", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, exp)
}

func (c *ExperimentController) GetAll(ctx *gin.Context) {
	experiments, err := c.service.GetAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to get experiments", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, experiments)
}

func (c *ExperimentController) Update(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid ID", Message: err.Error()})
		return
	}

	var req dto.UpdateExperimentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request", Message: err.Error()})
		return
	}

	exp, err := c.service.Update(id, &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to update experiment", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, exp)
}

func (c *ExperimentController) Delete(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid ID", Message: err.Error()})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to delete experiment", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse{Message: "Experiment deleted successfully"})
}
