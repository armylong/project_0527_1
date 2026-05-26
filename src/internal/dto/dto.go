package dto

import "time"

type CreateExperimentRequest struct {
	Name           string     `json:"name" binding:"required"`
	Owner          string     `json:"owner" binding:"required"`
	Status         string     `json:"status"`
	LayerID        *int       `json:"layer_id"`
	AudienceRuleID *int       `json:"audience_rule_id"`
	Description    *string    `json:"description"`
	StartDate      *time.Time `json:"start_date"`
	EndDate        *time.Time `json:"end_date"`
}

type UpdateExperimentRequest struct {
	Name           *string    `json:"name"`
	Status         *string    `json:"status"`
	LayerID        *int       `json:"layer_id"`
	AudienceRuleID *int       `json:"audience_rule_id"`
	Description    *string    `json:"description"`
	StartDate      *time.Time `json:"start_date"`
	EndDate        *time.Time `json:"end_date"`
}

type ExperimentResponse struct {
	ID              int        `json:"id"`
	Name            string     `json:"name"`
	Owner           string     `json:"owner"`
	Status          string     `json:"status"`
	LayerID         *int       `json:"layer_id,omitempty"`
	AudienceRuleID  *int       `json:"audience_rule_id,omitempty"`
	Description     *string    `json:"description,omitempty"`
	StartDate       *time.Time `json:"start_date,omitempty"`
	EndDate         *time.Time `json:"end_date,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type CreateExperimentLayerRequest struct {
	Name        string  `json:"name" binding:"required"`
	TrafficCap  int     `json:"traffic_cap"`
	Description *string `json:"description"`
}

type UpdateExperimentLayerRequest struct {
	Name        *string `json:"name"`
	TrafficCap  *int    `json:"traffic_cap"`
	Description *string `json:"description"`
}

type ExperimentLayerResponse struct {
	ID          int        `json:"id"`
	Name        string     `json:"name"`
	TrafficCap  int        `json:"traffic_cap"`
	Description *string    `json:"description,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CreateAudienceRuleRequest struct {
	Tag        string `json:"tag" binding:"required"`
	Expression string `json:"expression" binding:"required"`
}

type UpdateAudienceRuleRequest struct {
	Tag        *string `json:"tag"`
	Expression *string `json:"expression"`
}

type AudienceRuleResponse struct {
	ID         int       `json:"id"`
	Tag        string    `json:"tag"`
	Expression string    `json:"expression"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CreateVariantGroupRequest struct {
	ExperimentID int     `json:"experiment_id" binding:"required"`
	Name         string  `json:"name" binding:"required"`
	Ratio        int     `json:"ratio"`
	Description  *string `json:"description"`
}

type VariantGroupResponse struct {
	ID            int        `json:"id"`
	ExperimentID  int        `json:"experiment_id"`
	Name          string     `json:"name"`
	Ratio         int        `json:"ratio"`
	Description   *string    `json:"description,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

type ImportExposureLogRequest struct {
	Logs []ExposureLogInput `json:"logs" binding:"required"`
}

type ExposureLogInput struct {
	UserKey        string  `json:"user_key" binding:"required"`
	ExperimentID   int     `json:"experiment_id" binding:"required"`
	VariantGroupID *int    `json:"variant_group_id"`
	ExposedAt      string  `json:"exposed_at" binding:"required"`
}

type ExposureLogResponse struct {
	ID             int        `json:"id"`
	UserKey        string     `json:"user_key"`
	ExperimentID   int        `json:"experiment_id"`
	VariantGroupID *int       `json:"variant_group_id,omitempty"`
	ExposedAt      time.Time  `json:"exposed_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

type CreateMetricDefinitionRequest struct {
	Name        string  `json:"name" binding:"required"`
	Window      int     `json:"window" binding:"required"`
	Description *string `json:"description"`
}

type MetricDefinitionResponse struct {
	ID          int        `json:"id"`
	Name        string     `json:"name"`
	Window      int        `json:"window"`
	Description *string    `json:"description,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type PollutionCheckRequest struct {
	ExperimentIDs []int `json:"experiment_ids" binding:"required,min=2"`
}

type PollutionCheckResponse struct {
	TotalCases       int               `json:"total_cases"`
	HighRiskCases    int               `json:"high_risk_cases"`
	MediumRiskCases  int               `json:"medium_risk_cases"`
	LowRiskCases     int               `json:"low_risk_cases"`
	PollutionCases   []PollutionCaseDTO `json:"pollution_cases"`
}

type PollutionCaseDTO struct {
	ExperimentID        int     `json:"experiment_id"`
	RelatedExperimentID int     `json:"related_experiment_id"`
	Severity            string  `json:"severity"`
	Reason              string  `json:"reason"`
	OverlapPercentage   float64 `json:"overlap_percentage"`
	AffectedUsersCount  int     `json:"affected_users_count"`
}

type ConfidenceScoreRequest struct {
	ExperimentID int `json:"experiment_id" binding:"required"`
}

type ConfidenceScoreResponse struct {
	ExperimentID    int        `json:"experiment_id"`
	Score           float64    `json:"score"`
	Summary         string     `json:"summary"`
	MetricsEvaluated []string  `json:"metrics_evaluated"`
	ObservationDays int        `json:"observation_days"`
	Issues          []string   `json:"issues"`
}

type RiskReportQuery struct {
	ExperimentID *int    `json:"experiment_id"`
	Severity     *string `json:"severity"`
	Status       *string `json:"status"`
	Page         int     `json:"page"`
	PageSize     int     `json:"page_size"`
}

type RiskReportResponse struct {
	Total  int                  `json:"total"`
	Page   int                  `json:"page"`
	Cases  []PollutionCaseDTO   `json:"cases"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
