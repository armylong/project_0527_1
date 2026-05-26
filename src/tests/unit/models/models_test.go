package models

import (
	"testing"
	"time"
	"pollution-api/src/internal/models"
)

func TestExperimentModel(t *testing.T) {
	now := time.Now()
	exp := models.Experiment{
		ID:              1,
		Name:            "Test Experiment",
		Owner:           "alice",
		Status:          "running",
		LayerID:         newInt(1),
		AudienceRuleID:  newInt(1),
		Description:     newString("Test"),
		StartDate:       &now,
		EndDate:         &now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if exp.ID != 1 {
		t.Errorf("Expected ID 1, got %d", exp.ID)
	}
	if exp.Name != "Test Experiment" {
		t.Errorf("Expected name 'Test Experiment', got '%s'", exp.Name)
	}
	if exp.Status != "running" {
		t.Errorf("Expected status 'running', got '%s'", exp.Status)
	}
}

func TestExperimentLayerModel(t *testing.T) {
	now := time.Now()
	layer := models.ExperimentLayer{
		ID:          1,
		Name:        "Layer_A",
		TrafficCap:  100,
		Description: newString("Test layer"),
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if layer.Name != "Layer_A" {
		t.Errorf("Expected name 'Layer_A', got '%s'", layer.Name)
	}
	if layer.TrafficCap != 100 {
		t.Errorf("Expected traffic cap 100, got %d", layer.TrafficCap)
	}
}

func TestAudienceRuleModel(t *testing.T) {
	now := time.Now()
	rule := models.AudienceRule{
		ID:         1,
		Tag:        "all_users",
		Expression: "true",
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if rule.Tag != "all_users" {
		t.Errorf("Expected tag 'all_users', got '%s'", rule.Tag)
	}
	if rule.Expression != "true" {
		t.Errorf("Expected expression 'true', got '%s'", rule.Expression)
	}
}

func TestExposureLogModel(t *testing.T) {
	now := time.Now()
	vgID := 1
	log := models.ExposureLog{
		ID:             1,
		UserKey:        "user001",
		ExperimentID:   1,
		VariantGroupID: &vgID,
		ExposedAt:      now,
		CreatedAt:      now,
	}

	if log.UserKey != "user001" {
		t.Errorf("Expected user_key 'user001', got '%s'", log.UserKey)
	}
	if log.ExperimentID != 1 {
		t.Errorf("Expected experiment_id 1, got %d", log.ExperimentID)
	}
}

func TestPollutionCaseModel(t *testing.T) {
	now := time.Now()
	overlap := 85.5
	affected := 2
	pollutionCase := models.PollutionCase{
		ID:                  1,
		ExperimentID:        1,
		RelatedExperimentID: 2,
		Severity:            "high",
		Reason:              "Test reason",
		OverlapPercentage:   &overlap,
		AffectedUsersCount:  &affected,
		DetectedAt:          now,
		Status:              "detected",
	}

	if pollutionCase.Severity != "high" {
		t.Errorf("Expected severity 'high', got '%s'", pollutionCase.Severity)
	}
	if *pollutionCase.OverlapPercentage != 85.5 {
		t.Errorf("Expected overlap 85.5, got %f", *pollutionCase.OverlapPercentage)
	}
}

func TestConfidenceReportModel(t *testing.T) {
	now := time.Now()
	obsDays := 30
	report := models.ConfidenceReport{
		ID:               1,
		ExperimentID:     1,
		Score:            85.0,
		Summary:          "Test summary",
		MetricsEvaluated: newString("sample_size,window"),
		ObservationDays:  &obsDays,
		Issues:           newString(""),
		CreatedAt:        now,
	}

	if report.Score != 85.0 {
		t.Errorf("Expected score 85.0, got %f", report.Score)
	}
	if *report.ObservationDays != 30 {
		t.Errorf("Expected observation days 30, got %d", *report.ObservationDays)
	}
}

func newInt(i int) *int {
	return &i
}

func newString(s string) *string {
	return &s
}
