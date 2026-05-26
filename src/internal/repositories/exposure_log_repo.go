package repositories

import (
	"database/sql"
	"pollution-api/src/internal/models"
	"time"
)

type ExposureLogRepository struct {
	db *sql.DB
}

func NewExposureLogRepository(db *sql.DB) *ExposureLogRepository {
	return &ExposureLogRepository{db: db}
}

func (r *ExposureLogRepository) Create(log *models.ExposureLog) error {
	query := `
		INSERT INTO exposure_logs (user_key, experiment_id, variant_group_id, exposed_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`

	return r.db.QueryRow(query, log.UserKey, log.ExperimentID, log.VariantGroupID, log.ExposedAt).
		Scan(&log.ID, &log.CreatedAt)
}

func (r *ExposureLogRepository) BatchCreate(logs []models.ExposureLog) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO exposure_logs (user_key, experiment_id, variant_group_id, exposed_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for i := range logs {
		var id int
		var createdAt time.Time
		err := stmt.QueryRow(logs[i].UserKey, logs[i].ExperimentID,
			logs[i].VariantGroupID, logs[i].ExposedAt).Scan(&id, &createdAt)
		if err != nil {
			return err
		}
		logs[i].ID = id
		logs[i].CreatedAt = createdAt
	}

	return tx.Commit()
}

func (r *ExposureLogRepository) GetByExperimentID(experimentID int) ([]models.ExposureLog, error) {
	query := `
		SELECT id, user_key, experiment_id, variant_group_id, exposed_at, created_at
		FROM exposure_logs WHERE experiment_id = $1 ORDER BY exposed_at`

	rows, err := r.db.Query(query, experimentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.ExposureLog
	for rows.Next() {
		var log models.ExposureLog
		err := rows.Scan(
			&log.ID, &log.UserKey, &log.ExperimentID, &log.VariantGroupID,
			&log.ExposedAt, &log.CreatedAt)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, nil
}

func (r *ExposureLogRepository) GetByUserKey(userKey string) ([]models.ExposureLog, error) {
	query := `
		SELECT id, user_key, experiment_id, variant_group_id, exposed_at, created_at
		FROM exposure_logs WHERE user_key = $1 ORDER BY exposed_at`

	rows, err := r.db.Query(query, userKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.ExposureLog
	for rows.Next() {
		var log models.ExposureLog
		err := rows.Scan(
			&log.ID, &log.UserKey, &log.ExperimentID, &log.VariantGroupID,
			&log.ExposedAt, &log.CreatedAt)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, nil
}

func (r *ExposureLogRepository) GetByExperimentIDs(experimentIDs []int) ([]models.ExposureLog, error) {
	query := `
		SELECT id, user_key, experiment_id, variant_group_id, exposed_at, created_at
		FROM exposure_logs WHERE experiment_id = ANY($1) ORDER BY user_key, exposed_at`

	rows, err := r.db.Query(query, experimentIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.ExposureLog
	for rows.Next() {
		var log models.ExposureLog
		err := rows.Scan(
			&log.ID, &log.UserKey, &log.ExperimentID, &log.VariantGroupID,
			&log.ExposedAt, &log.CreatedAt)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, nil
}

func (r *ExposureLogRepository) GetAll() ([]models.ExposureLog, error) {
	query := `
		SELECT id, user_key, experiment_id, variant_group_id, exposed_at, created_at
		FROM exposure_logs ORDER BY id LIMIT 1000`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.ExposureLog
	for rows.Next() {
		var log models.ExposureLog
		err := rows.Scan(
			&log.ID, &log.UserKey, &log.ExperimentID, &log.VariantGroupID,
			&log.ExposedAt, &log.CreatedAt)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, nil
}

func (r *ExposureLogRepository) DeleteByExperimentID(experimentID int) error {
	_, err := r.db.Exec("DELETE FROM exposure_logs WHERE experiment_id = $1", experimentID)
	return err
}
