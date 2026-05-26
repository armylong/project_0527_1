package repositories

import (
	"database/sql"
	"pollution-api/src/internal/models"
)

type ConfidenceReportRepository struct {
	db *sql.DB
}

func NewConfidenceReportRepository(db *sql.DB) *ConfidenceReportRepository {
	return &ConfidenceReportRepository{db: db}
}

func (r *ConfidenceReportRepository) Create(report *models.ConfidenceReport) error {
	query := `
		INSERT INTO confidence_reports (experiment_id, score, summary, metrics_evaluated, observation_days, issues)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at`

	return r.db.QueryRow(query, report.ExperimentID, report.Score, report.Summary,
		report.MetricsEvaluated, report.ObservationDays, report.Issues).
		Scan(&report.ID, &report.CreatedAt)
}

func (r *ConfidenceReportRepository) GetByID(id int) (*models.ConfidenceReport, error) {
	query := `
		SELECT id, experiment_id, score, summary, metrics_evaluated, observation_days, issues, created_at
		FROM confidence_reports WHERE id = $1`

	report := &models.ConfidenceReport{}
	err := r.db.QueryRow(query, id).Scan(
		&report.ID, &report.ExperimentID, &report.Score, &report.Summary,
		&report.MetricsEvaluated, &report.ObservationDays, &report.Issues, &report.CreatedAt)
	if err != nil {
		return nil, err
	}
	return report, nil
}

func (r *ConfidenceReportRepository) GetByExperimentID(experimentID int) (*models.ConfidenceReport, error) {
	query := `
		SELECT id, experiment_id, score, summary, metrics_evaluated, observation_days, issues, created_at
		FROM confidence_reports WHERE experiment_id = $1 ORDER BY created_at DESC LIMIT 1`

	report := &models.ConfidenceReport{}
	err := r.db.QueryRow(query, experimentID).Scan(
		&report.ID, &report.ExperimentID, &report.Score, &report.Summary,
		&report.MetricsEvaluated, &report.ObservationDays, &report.Issues, &report.CreatedAt)
	if err != nil {
		return nil, err
	}
	return report, nil
}

func (r *ConfidenceReportRepository) GetAll() ([]models.ConfidenceReport, error) {
	query := `
		SELECT id, experiment_id, score, summary, metrics_evaluated, observation_days, issues, created_at
		FROM confidence_reports ORDER BY created_at DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []models.ConfidenceReport
	for rows.Next() {
		var report models.ConfidenceReport
		err := rows.Scan(
			&report.ID, &report.ExperimentID, &report.Score, &report.Summary,
			&report.MetricsEvaluated, &report.ObservationDays, &report.Issues, &report.CreatedAt)
		if err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}
	return reports, nil
}

func (r *ConfidenceReportRepository) Update(report *models.ConfidenceReport) error {
	query := `
		UPDATE confidence_reports 
		SET score = $1, summary = $2, metrics_evaluated = $3, observation_days = $4, issues = $5
		WHERE id = $6`

	_, err := r.db.Exec(query, report.Score, report.Summary, report.MetricsEvaluated,
		report.ObservationDays, report.Issues, report.ID)
	return err
}

func (r *ConfidenceReportRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM confidence_reports WHERE id = $1", id)
	return err
}

func (r *ConfidenceReportRepository) DeleteByExperimentID(experimentID int) error {
	_, err := r.db.Exec("DELETE FROM confidence_reports WHERE experiment_id = $1", experimentID)
	return err
}
