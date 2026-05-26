package controllers

import (
	"net/http"
	"pollution-api/src/internal/dto"
	"pollution-api/src/internal/services"
	"github.com/gin-gonic/gin"
)

type AnalysisController struct {
	pollutionService *services.PollutionAnalysisService
	riskReportService *services.RiskReportService
}

func NewAnalysisController(
	pollutionService *services.PollutionAnalysisService,
	riskReportService *services.RiskReportService,
) *AnalysisController {
	return &AnalysisController{
		pollutionService:  pollutionService,
		riskReportService: riskReportService,
	}
}

func (c *AnalysisController) CheckPollution(ctx *gin.Context) {
	var req dto.PollutionCheckRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request", Message: err.Error()})
		return
	}

	result, err := c.pollutionService.CheckPollution(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to check pollution", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *AnalysisController) CalculateConfidence(ctx *gin.Context) {
	var req dto.ConfidenceScoreRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request", Message: err.Error()})
		return
	}

	result, err := c.pollutionService.CalculateConfidence(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to calculate confidence", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *AnalysisController) QueryRiskReports(ctx *gin.Context) {
	var req dto.RiskReportQuery
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request", Message: err.Error()})
		return
	}

	result, err := c.riskReportService.Query(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to query reports", Message: err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}
