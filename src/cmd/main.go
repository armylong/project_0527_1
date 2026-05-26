package main

import (
	"fmt"
	"log"
	"pollution-api/src/internal/config"
	"pollution-api/src/internal/controllers"
	"pollution-api/src/internal/db"
	"pollution-api/src/internal/repositories"
	"pollution-api/src/internal/routes"
	"pollution-api/src/internal/services"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	database, err := db.Connect(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	if err := db.InitSchema(database); err != nil {
		log.Fatalf("Failed to initialize schema: %v", err)
	}

	log.Println("Database connected and schema initialized successfully")

	expRepo := repositories.NewExperimentRepository(database)
	layerRepo := repositories.NewExperimentLayerRepository(database)
	audienceRepo := repositories.NewAudienceRuleRepository(database)
	variantRepo := repositories.NewVariantGroupRepository(database)
	exposureRepo := repositories.NewExposureLogRepository(database)
	metricRepo := repositories.NewMetricDefinitionRepository(database)
	pollutionRepo := repositories.NewPollutionCaseRepository(database)

	expService := services.NewExperimentService(expRepo)
	layerService := services.NewExperimentLayerService(layerRepo)
	audienceService := services.NewAudienceRuleService(audienceRepo)
	variantService := services.NewVariantGroupService(variantRepo)
	exposureService := services.NewExposureLogService(exposureRepo)
	metricService := services.NewMetricDefinitionService(metricRepo)
	pollutionService := services.NewPollutionAnalysisService(
		expRepo, layerRepo, audienceRepo, exposureRepo, pollutionRepo,
	)
	riskReportService := services.NewRiskReportService(pollutionRepo)

	expCtrl := controllers.NewExperimentController(expService)
	layerCtrl := controllers.NewExperimentLayerController(layerService)
	audienceCtrl := controllers.NewAudienceRuleController(audienceService)
	variantCtrl := controllers.NewVariantGroupController(variantService)
	exposureCtrl := controllers.NewExposureLogController(exposureService)
	analysisCtrl := controllers.NewAnalysisController(pollutionService, riskReportService)
	metricCtrl := controllers.NewMetricDefinitionController(metricService)

	r := gin.Default()

	routes.SetupRoutes(r, expCtrl, layerCtrl, audienceCtrl, variantCtrl, exposureCtrl, analysisCtrl, metricCtrl)

	addr := fmt.Sprintf("%s:%d", cfg.App.Host, cfg.App.Port)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
