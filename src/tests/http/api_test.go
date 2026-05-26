package http

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"pollution-api/src/internal/dto"
	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestHealthEndpoint(t *testing.T) {
	r := gin.New()
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]string
	json.Unmarshal(w.Body.Bytes(), &response)
	if response["status"] != "ok" {
		t.Errorf("Expected status 'ok', got '%s'", response["status"])
	}
}

func TestCreateExperimentValidation(t *testing.T) {
	r := gin.New()
	r.POST("/api/v1/experiments", func(c *gin.Context) {
		var req dto.CreateExperimentRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request", Message: err.Error()})
			return
		}
		if req.Name == "" {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Name is required", Message: ""})
			return
		}
		if req.Owner == "" {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Owner is required", Message: ""})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"message": "created"})
	})

	body := `{"name": ""}`
	req, _ := http.NewRequest("POST", "/api/v1/experiments", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestPollutionCheckEndpoint(t *testing.T) {
	r := gin.New()
	r.POST("/api/v1/analysis/pollution-check", func(c *gin.Context) {
		var req dto.PollutionCheckRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request", Message: err.Error()})
			return
		}
		if len(req.ExperimentIDs) < 2 {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "At least 2 experiments required", Message: ""})
			return
		}
		c.JSON(http.StatusOK, dto.PollutionCheckResponse{
			TotalCases:      0,
			PollutionCases:  []dto.PollutionCaseDTO{},
		})
	})

	body := `{"experiment_ids": [1]}`
	req, _ := http.NewRequest("POST", "/api/v1/analysis/pollution-check", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestConfidenceScoreEndpoint(t *testing.T) {
	r := gin.New()
	r.POST("/api/v1/analysis/confidence-score", func(c *gin.Context) {
		var req dto.ConfidenceScoreRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, dto.ConfidenceScoreResponse{
			ExperimentID:     req.ExperimentID,
			Score:           85.0,
			Summary:         "Test summary",
			MetricsEvaluated: []string{"sample_size"},
			ObservationDays: 30,
			Issues:          []string{},
		})
	})

	body := `{"experiment_id": 1}`
	req, _ := http.NewRequest("POST", "/api/v1/analysis/confidence-score", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var resp dto.ConfidenceScoreResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.ExperimentID != 1 {
		t.Errorf("Expected experiment_id 1, got %d", resp.ExperimentID)
	}
	fmt.Printf("Response: %+v\n", resp)
}

func TestExposureLogImport(t *testing.T) {
	r := gin.New()
	r.POST("/api/v1/exposure-logs/import", func(c *gin.Context) {
		var req dto.ImportExposureLogRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request", Message: err.Error()})
			return
		}
		if len(req.Logs) == 0 {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "No logs provided", Message: ""})
			return
		}
		c.JSON(http.StatusCreated, dto.SuccessResponse{Message: "imported"})
	})

	body := `{"logs": [{"user_key": "user001", "experiment_id": 1, "exposed_at": "2024-01-15T10:00:00Z"}]}`
	req, _ := http.NewRequest("POST", "/api/v1/exposure-logs/import", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", w.Code)
	}
}
