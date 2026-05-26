package controllers

import (
	"net/http"
	"strconv"
	"pollution-api/src/internal/dto"
	"pollution-api/src/internal/services"
	"github.com/gin-gonic/gin"
)

type VariantGroupController struct {
	service *services.VariantGroupService
}

func NewVariantGroupController(service *services.VariantGroupService) *VariantGroupController {
	return &VariantGroupController{service: service}
}

func (c *VariantGroupController) Create(ctx *gin.Context) {
	var req dto.CreateVariantGroupRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request", Message: err.Error()})
		return
	}

	vg, err := c.service.Create(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to create variant group", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, vg)
}

func (c *VariantGroupController) GetByID(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid ID", Message: err.Error()})
		return
	}

	vg, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "Variant group not found", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, vg)
}

func (c *VariantGroupController) GetByExperimentID(ctx *gin.Context) {
	expID, err := strconv.Atoi(ctx.Param("experiment_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid experiment ID", Message: err.Error()})
		return
	}

	groups, err := c.service.GetByExperimentID(expID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to get variant groups", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, groups)
}

func (c *VariantGroupController) GetAll(ctx *gin.Context) {
	groups, err := c.service.GetAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to get variant groups", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, groups)
}

func (c *VariantGroupController) Delete(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid ID", Message: err.Error()})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to delete variant group", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse{Message: "Variant group deleted successfully"})
}
