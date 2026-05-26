package dto

import (
	"encoding/json"
	"testing"
	"time"
	"pollution-api/src/internal/dto"
)

func TestExperimentDTO(t *testing.T) {
	now := time.Now()
	exp := dto.ExperimentResponse{
		ID:             1,
		Name:           "Test Experiment",
		Owner:          "alice",
		Status:         "running",
		LayerID:        newInt(1),
		AudienceRuleID: newInt(1),
		Description:    newString("Test description"),
		StartDate:      &now,
		EndDate:        &now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	data, err := json.Marshal(exp)
	if err != nil {
		t.Errorf("Failed to marshal: %v", err)
	}

	var decoded dto.ExperimentResponse
	err = json.Unmarshal(data, &decoded)
	if err != nil {
		t.Errorf("Failed to unmarshal: %v", err)
	}

	if decoded.ID != exp.ID {
		t.Errorf("ID mismatch: expected %d, got %d", exp.ID, decoded.ID)
	}
	if decoded.Name != exp.Name {
		t.Errorf("Name mismatch: expected %s, got %s", exp.Name, decoded.Name)
	}
}

func TestPollutionCheckRequest(t *testing.T) {
	req := dto.PollutionCheckRequest{
		ExperimentIDs: []int{1, 2, 3},
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Errorf("Failed to marshal: %v", err)
	}

	var decoded dto.PollutionCheckRequest
	err = json.Unmarshal(data, &decoded)
	if err != nil {
		t.Errorf("Failed to unmarshal: %v", err)
	}

	if len(decoded.ExperimentIDs) != 3 {
		t.Errorf("Expected 3 experiment IDs, got %d", len(decoded.ExperimentIDs))
	}
}

func TestPollutionCheckResponse(t *testing.T) {
	resp := dto.PollutionCheckResponse{
		TotalCases:      2,
		HighRiskCases:   1,
		MediumRiskCases: 1,
		LowRiskCases:    0,
		PollutionCases: []dto.PollutionCaseDTO{
			{
				ExperimentID:        1,
				RelatedExperimentID: 2,
				Severity:            "high",
				Reason:              "Test reason",
				OverlapPercentage:   85.0,
				AffectedUsersCount:  2,
			},
		},
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Errorf("Failed to marshal: %v", err)
	}

	var decoded dto.PollutionCheckResponse
	err = json.Unmarshal(data, &decoded)
	if err != nil {
		t.Errorf("Failed to unmarshal: %v", err)
	}

	if decoded.TotalCases != 2 {
		t.Errorf("Expected 2 total cases, got %d", decoded.TotalCases)
	}
	if decoded.HighRiskCases != 1 {
		t.Errorf("Expected 1 high risk case, got %d", decoded.HighRiskCases)
	}
}

func TestConfidenceScoreResponse(t *testing.T) {
	resp := dto.ConfidenceScoreResponse{
		ExperimentID:     1,
		Score:           85.5,
		Summary:         "Test summary",
		MetricsEvaluated: []string{"sample_size", "observation_window"},
		ObservationDays: 30,
		Issues:          []string{},
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Errorf("Failed to marshal: %v", err)
	}

	var decoded dto.ConfidenceScoreResponse
	err = json.Unmarshal(data, &decoded)
	if err != nil {
		t.Errorf("Failed to unmarshal: %v", err)
	}

	if decoded.Score != 85.5 {
		t.Errorf("Expected score 85.5, got %f", decoded.Score)
	}
	if len(decoded.MetricsEvaluated) != 2 {
		t.Errorf("Expected 2 metrics, got %d", len(decoded.MetricsEvaluated))
	}
}

func newInt(i int) *int {
	return &i
}

func newString(s string) *string {
	return &s
}
