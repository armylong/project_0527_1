package repositories

import (
	"database/sql"
	"pollution-api/src/internal/models"
)

type VariantGroupRepository struct {
	db *sql.DB
}

func NewVariantGroupRepository(db *sql.DB) *VariantGroupRepository {
	return &VariantGroupRepository{db: db}
}

func (r *VariantGroupRepository) Create(vg *models.VariantGroup) error {
	query := `
		INSERT INTO variant_groups (experiment_id, name, ratio, description)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`

	return r.db.QueryRow(query, vg.ExperimentID, vg.Name, vg.Ratio, vg.Description).
		Scan(&vg.ID, &vg.CreatedAt)
}

func (r *VariantGroupRepository) GetByID(id int) (*models.VariantGroup, error) {
	query := `
		SELECT id, experiment_id, name, ratio, description, created_at
		FROM variant_groups WHERE id = $1`

	vg := &models.VariantGroup{}
	err := r.db.QueryRow(query, id).Scan(
		&vg.ID, &vg.ExperimentID, &vg.Name, &vg.Ratio, &vg.Description, &vg.CreatedAt)
	if err != nil {
		return nil, err
	}
	return vg, nil
}

func (r *VariantGroupRepository) GetByExperimentID(experimentID int) ([]models.VariantGroup, error) {
	query := `
		SELECT id, experiment_id, name, ratio, description, created_at
		FROM variant_groups WHERE experiment_id = $1 ORDER BY id`

	rows, err := r.db.Query(query, experimentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []models.VariantGroup
	for rows.Next() {
		var vg models.VariantGroup
		err := rows.Scan(
			&vg.ID, &vg.ExperimentID, &vg.Name, &vg.Ratio, &vg.Description, &vg.CreatedAt)
		if err != nil {
			return nil, err
		}
		groups = append(groups, vg)
	}
	return groups, nil
}

func (r *VariantGroupRepository) GetAll() ([]models.VariantGroup, error) {
	query := `
		SELECT id, experiment_id, name, ratio, description, created_at
		FROM variant_groups ORDER BY id`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []models.VariantGroup
	for rows.Next() {
		var vg models.VariantGroup
		err := rows.Scan(
			&vg.ID, &vg.ExperimentID, &vg.Name, &vg.Ratio, &vg.Description, &vg.CreatedAt)
		if err != nil {
			return nil, err
		}
		groups = append(groups, vg)
	}
	return groups, nil
}

func (r *VariantGroupRepository) Update(vg *models.VariantGroup) error {
	query := `
		UPDATE variant_groups 
		SET name = $1, ratio = $2, description = $3
		WHERE id = $4`

	_, err := r.db.Exec(query, vg.Name, vg.Ratio, vg.Description, vg.ID)
	return err
}

func (r *VariantGroupRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM variant_groups WHERE id = $1", id)
	return err
}
