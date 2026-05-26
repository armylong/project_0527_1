package controllers

import (
	"net/http"
	"strconv"
	"pollution-api/src/internal/dto"
	"pollution-api/src/internal/services"
	"github.com/gin-gonic/gin"
)

type AudienceRuleController struct {
	service *services.AudienceRuleService
}

func NewAudienceRuleController(service *services.AudienceRuleService) *AudienceRuleController {
	return &AudienceRuleController{service: service}
}

func (c *AudienceRuleController) Create(ctx *gin.Context) {
	var req dto.CreateAudienceRuleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request", Message: err.Error()})
		return
	}

	rule, err := c.service.Create(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to create rule", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, rule)
}

func (c *AudienceRuleController) GetByID(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid ID", Message: err.Error()})
		return
	}

	rule, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "Rule not found", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, rule)
}

func (c *AudienceRuleController) GetAll(ctx *gin.Context) {
	rules, err := c.service.GetAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to get rules", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, rules)
}

func (c *AudienceRuleController) Update(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid ID", Message: err.Error()})
		return
	}

	var req dto.UpdateAudienceRuleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request", Message: err.Error()})
		return
	}

	rule, err := c.service.Update(id, &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to update rule", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, rule)
}

func (c *AudienceRuleController) Delete(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid ID", Message: err.Error()})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to delete rule", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse{Message: "Rule deleted successfully"})
}
