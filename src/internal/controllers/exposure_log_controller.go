package controllers

import (
	"net/http"
	"strconv"
	"pollution-api/src/internal/dto"
	"pollution-api/src/internal/services"
	"github.com/gin-gonic/gin"
)

type ExposureLogController struct {
	service *services.ExposureLogService
}

func NewExposureLogController(service *services.ExposureLogService) *ExposureLogController {
	return &ExposureLogController{service: service}
}

func (c *ExposureLogController) Import(ctx *gin.Context) {
	var req dto.ImportExposureLogRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request", Message: err.Error()})
		return
	}

	logs, err := c.service.Import(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to import logs", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, dto.SuccessResponse{
		Message: "Exposure logs imported successfully",
		Data:    logs,
	})
}

func (c *ExposureLogController) GetByExperimentID(ctx *gin.Context) {
	expID, err := strconv.Atoi(ctx.Param("experiment_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid experiment ID", Message: err.Error()})
		return
	}

	logs, err := c.service.GetByExperimentID(expID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to get logs", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, logs)
}

func (c *ExposureLogController) GetByUserKey(ctx *gin.Context) {
	userKey := ctx.Param("user_key")

	logs, err := c.service.GetByUserKey(userKey)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to get logs", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, logs)
}

func (c *ExposureLogController) GetAll(ctx *gin.Context) {
	logs, err := c.service.GetAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to get logs", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, logs)
}
