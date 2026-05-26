package repositories

import (
	"database/sql"
	"pollution-api/src/internal/models"
)

type ExperimentRepository struct {
	db *sql.DB
}

func NewExperimentRepository(db *sql.DB) *ExperimentRepository {
	return &ExperimentRepository{db: db}
}

func (r *ExperimentRepository) Create(exp *models.Experiment) error {
	query := `
		INSERT INTO experiments (name, owner, status, layer_id, audience_rule_id, description, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at`

	return r.db.QueryRow(query, exp.Name, exp.Owner, exp.Status, exp.LayerID,
		exp.AudienceRuleID, exp.Description, exp.StartDate, exp.EndDate).
		Scan(&exp.ID, &exp.CreatedAt, &exp.UpdatedAt)
}

func (r *ExperimentRepository) GetByID(id int) (*models.Experiment, error) {
	query := `
		SELECT id, name, owner, status, layer_id, audience_rule_id, description, start_date, end_date, created_at, updated_at
		FROM experiments WHERE id = $1`

	exp := &models.Experiment{}
	err := r.db.QueryRow(query, id).Scan(
		&exp.ID, &exp.Name, &exp.Owner, &exp.Status, &exp.LayerID,
		&exp.AudienceRuleID, &exp.Description, &exp.StartDate, &exp.EndDate,
		&exp.CreatedAt, &exp.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return exp, nil
}

func (r *ExperimentRepository) GetAll() ([]models.Experiment, error) {
	query := `
		SELECT id, name, owner, status, layer_id, audience_rule_id, description, start_date, end_date, created_at, updated_at
		FROM experiments ORDER BY id`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var experiments []models.Experiment
	for rows.Next() {
		var exp models.Experiment
		err := rows.Scan(
			&exp.ID, &exp.Name, &exp.Owner, &exp.Status, &exp.LayerID,
			&exp.AudienceRuleID, &exp.Description, &exp.StartDate, &exp.EndDate,
			&exp.CreatedAt, &exp.UpdatedAt)
		if err != nil {
			return nil, err
		}
		experiments = append(experiments, exp)
	}
	return experiments, nil
}

func (r *ExperimentRepository) Update(exp *models.Experiment) error {
	query := `
		UPDATE experiments 
		SET name = $1, owner = $2, status = $3, layer_id = $4, audience_rule_id = $5,
			description = $6, start_date = $7, end_date = $8, updated_at = CURRENT_TIMESTAMP
		WHERE id = $9
		RETURNING updated_at`

	return r.db.QueryRow(query, exp.Name, exp.Owner, exp.Status, exp.LayerID,
		exp.AudienceRuleID, exp.Description, exp.StartDate, exp.EndDate, exp.ID).
		Scan(&exp.UpdatedAt)
}

func (r *ExperimentRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM experiments WHERE id = $1", id)
	return err
}

func (r *ExperimentRepository) GetByIDs(ids []int) ([]models.Experiment, error) {
	query := `
		SELECT id, name, owner, status, layer_id, audience_rule_id, description, start_date, end_date, created_at, updated_at
		FROM experiments WHERE id = ANY($1)`

	rows, err := r.db.Query(query, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var experiments []models.Experiment
	for rows.Next() {
		var exp models.Experiment
		err := rows.Scan(
			&exp.ID, &exp.Name, &exp.Owner, &exp.Status, &exp.LayerID,
			&exp.AudienceRuleID, &exp.Description, &exp.StartDate, &exp.EndDate,
			&exp.CreatedAt, &exp.UpdatedAt)
		if err != nil {
			return nil, err
		}
		experiments = append(experiments, exp)
	}
	return experiments, nil
}
