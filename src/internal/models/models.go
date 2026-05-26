package models

import "time"

type Experiment struct {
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

type ExperimentLayer struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	TrafficCap  int       `json:"traffic_cap"`
	Description *string   `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type AudienceRule struct {
	ID         int       `json:"id"`
	Tag        string    `json:"tag"`
	Expression string    `json:"expression"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type VariantGroup struct {
	ID            int        `json:"id"`
	ExperimentID  int        `json:"experiment_id"`
	Name          string     `json:"name"`
	Ratio         int        `json:"ratio"`
	Description   *string    `json:"description,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

type ExposureLog struct {
	ID             int        `json:"id"`
	UserKey        string     `json:"user_key"`
	ExperimentID   int        `json:"experiment_id"`
	VariantGroupID *int       `json:"variant_group_id,omitempty"`
	ExposedAt      time.Time  `json:"exposed_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

type MetricDefinition struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Window      int       `json:"window"`
	Description *string   `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type PollutionCase struct {
	ID                    int        `json:"id"`
	ExperimentID          int        `json:"experiment_id"`
	RelatedExperimentID   int        `json:"related_experiment_id"`
	Severity              string     `json:"severity"`
	Reason                string     `json:"reason"`
	OverlapPercentage     *float64   `json:"overlap_percentage,omitempty"`
	AffectedUsersCount    *int       `json:"affected_users_count,omitempty"`
	DetectedAt            time.Time  `json:"detected_at"`
	Status                string     `json:"status"`
}

type ConfidenceReport struct {
	ID                int        `json:"id"`
	ExperimentID      int        `json:"experiment_id"`
	Score             float64    `json:"score"`
	Summary           string     `json:"summary"`
	MetricsEvaluated  *string    `json:"metrics_evaluated,omitempty"`
	ObservationDays   *int       `json:"observation_days,omitempty"`
	Issues            *string    `json:"issues,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}
