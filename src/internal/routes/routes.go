package routes

import (
	"pollution-api/src/internal/controllers"
	"pollution-api/src/internal/services"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine,
	expCtrl *controllers.ExperimentController,
	layerCtrl *controllers.ExperimentLayerController,
	audienceCtrl *controllers.AudienceRuleController,
	variantCtrl *controllers.VariantGroupController,
	exposureCtrl *controllers.ExposureLogController,
	analysisCtrl *controllers.AnalysisController,
	metricCtrl *controllers.MetricDefinitionController,
) {
	api := r.Group("/api/v1")
	{
		experiments := api.Group("/experiments")
		{
			experiments.POST("", expCtrl.Create)
			experiments.GET("", expCtrl.GetAll)
			experiments.GET("/:id", expCtrl.GetByID)
			experiments.PUT("/:id", expCtrl.Update)
			experiments.DELETE("/:id", expCtrl.Delete)
		}

		layers := api.Group("/layers")
		{
			layers.POST("", layerCtrl.Create)
			layers.GET("", layerCtrl.GetAll)
			layers.GET("/:id", layerCtrl.GetByID)
			layers.PUT("/:id", layerCtrl.Update)
			layers.DELETE("/:id", layerCtrl.Delete)
		}

		audienceRules := api.Group("/audience-rules")
		{
			audienceRules.POST("", audienceCtrl.Create)
			audienceRules.GET("", audienceCtrl.GetAll)
			audienceRules.GET("/:id", audienceCtrl.GetByID)
			audienceRules.PUT("/:id", audienceCtrl.Update)
			audienceRules.DELETE("/:id", audienceCtrl.Delete)
		}

		variantGroups := api.Group("/variant-groups")
		{
			variantGroups.POST("", variantCtrl.Create)
			variantGroups.GET("", variantCtrl.GetAll)
			variantGroups.GET("/:id", variantCtrl.GetByID)
			variantGroups.GET("/experiment/:experiment_id", variantCtrl.GetByExperimentID)
			variantGroups.DELETE("/:id", variantCtrl.Delete)
		}

		exposureLogs := api.Group("/exposure-logs")
		{
			exposureLogs.POST("/import", exposureCtrl.Import)
			exposureLogs.GET("", exposureCtrl.GetAll)
			exposureLogs.GET("/experiment/:experiment_id", exposureCtrl.GetByExperimentID)
			exposureLogs.GET("/user/:user_key", exposureCtrl.GetByUserKey)
		}

		metrics := api.Group("/metrics")
		{
			metrics.POST("", metricCtrl.Create)
			metrics.GET("", metricCtrl.GetAll)
			metrics.GET("/:id", metricCtrl.GetByID)
			metrics.DELETE("/:id", metricCtrl.Delete)
		}

		analysis := api.Group("/analysis")
		{
			analysis.POST("/pollution-check", analysisCtrl.CheckPollution)
			analysis.POST("/confidence-score", analysisCtrl.CalculateConfidence)
			analysis.GET("/risk-reports", analysisCtrl.QueryRiskReports)
		}
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}

func NewExperimentService(svc *services.ExperimentService) *services.ExperimentService {
	return svc
}
