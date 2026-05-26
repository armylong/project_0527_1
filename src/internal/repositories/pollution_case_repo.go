package repositories

import (
	"database/sql"
	"pollution-api/src/internal/models"
)

type PollutionCaseRepository struct {
	db *sql.DB
}

func NewPollutionCaseRepository(db *sql.DB) *PollutionCaseRepository {
	return &PollutionCaseRepository{db: db}
}

func (r *PollutionCaseRepository) Create(pollutionCase *models.PollutionCase) error {
	query := `
		INSERT INTO pollution_cases (experiment_id, related_experiment_id, severity, reason, overlap_percentage, affected_users_count, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, detected_at`

	return r.db.QueryRow(query, pollutionCase.ExperimentID, pollutionCase.RelatedExperimentID,
		pollutionCase.Severity, pollutionCase.Reason, pollutionCase.OverlapPercentage,
		pollutionCase.AffectedUsersCount, pollutionCase.Status).
		Scan(&pollutionCase.ID, &pollutionCase.DetectedAt)
}

func (r *PollutionCaseRepository) GetByID(id int) (*models.PollutionCase, error) {
	query := `
		SELECT id, experiment_id, related_experiment_id, severity, reason, overlap_percentage, affected_users_count, detected_at, status
		FROM pollution_cases WHERE id = $1`

	pollutionCase := &models.PollutionCase{}
	err := r.db.QueryRow(query, id).Scan(
		&pollutionCase.ID, &pollutionCase.ExperimentID, &pollutionCase.RelatedExperimentID,
		&pollutionCase.Severity, &pollutionCase.Reason, &pollutionCase.OverlapPercentage,
		&pollutionCase.AffectedUsersCount, &pollutionCase.DetectedAt, &pollutionCase.Status)
	if err != nil {
		return nil, err
	}
	return pollutionCase, nil
}

func (r *PollutionCaseRepository) GetByExperimentID(experimentID int) ([]models.PollutionCase, error) {
	query := `
		SELECT id, experiment_id, related_experiment_id, severity, reason, overlap_percentage, affected_users_count, detected_at, status
		FROM pollution_cases WHERE experiment_id = $1 OR related_experiment_id = $1`

	rows, err := r.db.Query(query, experimentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cases []models.PollutionCase
	for rows.Next() {
		var pollutionCase models.PollutionCase
		err := rows.Scan(
			&pollutionCase.ID, &pollutionCase.ExperimentID, &pollutionCase.RelatedExperimentID,
			&pollutionCase.Severity, &pollutionCase.Reason, &pollutionCase.OverlapPercentage,
			&pollutionCase.AffectedUsersCount, &pollutionCase.DetectedAt, &pollutionCase.Status)
		if err != nil {
			return nil, err
		}
		cases = append(cases, pollutionCase)
	}
	return cases, nil
}

func (r *PollutionCaseRepository) GetAll(page, pageSize int) ([]models.PollutionCase, int, error) {
	countQuery := `SELECT COUNT(*) FROM pollution_cases`
	var total int
	if err := r.db.QueryRow(countQuery).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `
		SELECT id, experiment_id, related_experiment_id, severity, reason, overlap_percentage, affected_users_count, detected_at, status
		FROM pollution_cases 
		ORDER BY detected_at DESC 
		LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(query, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var cases []models.PollutionCase
	for rows.Next() {
		var pollutionCase models.PollutionCase
		err := rows.Scan(
			&pollutionCase.ID, &pollutionCase.ExperimentID, &pollutionCase.RelatedExperimentID,
			&pollutionCase.Severity, &pollutionCase.Reason, &pollutionCase.OverlapPercentage,
			&pollutionCase.AffectedUsersCount, &pollutionCase.DetectedAt, &pollutionCase.Status)
		if err != nil {
			return nil, 0, err
		}
		cases = append(cases, pollutionCase)
	}
	return cases, total, nil
}

func (r *PollutionCaseRepository) Update(pollutionCase *models.PollutionCase) error {
	query := `
		UPDATE pollution_cases 
		SET severity = $1, reason = $2, status = $3
		WHERE id = $4`

	_, err := r.db.Exec(query, pollutionCase.Severity, pollutionCase.Reason, pollutionCase.Status, pollutionCase.ID)
	return err
}

func (r *PollutionCaseRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM pollution_cases WHERE id = $1", id)
	return err
}

func (r *PollutionCaseRepository) DeleteByExperimentID(experimentID int) error {
	_, err := r.db.Exec("DELETE FROM pollution_cases WHERE experiment_id = $1 OR related_experiment_id = $1", experimentID)
	return err
}
