package repositories

import (
	"database/sql"
	"pollution-api/src/internal/models"
)

type ExperimentLayerRepository struct {
	db *sql.DB
}

func NewExperimentLayerRepository(db *sql.DB) *ExperimentLayerRepository {
	return &ExperimentLayerRepository{db: db}
}

func (r *ExperimentLayerRepository) Create(layer *models.ExperimentLayer) error {
	query := `
		INSERT INTO experiment_layers (name, traffic_cap, description)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at`

	return r.db.QueryRow(query, layer.Name, layer.TrafficCap, layer.Description).
		Scan(&layer.ID, &layer.CreatedAt, &layer.UpdatedAt)
}

func (r *ExperimentLayerRepository) GetByID(id int) (*models.ExperimentLayer, error) {
	query := `
		SELECT id, name, traffic_cap, description, created_at, updated_at
		FROM experiment_layers WHERE id = $1`

	layer := &models.ExperimentLayer{}
	err := r.db.QueryRow(query, id).Scan(
		&layer.ID, &layer.Name, &layer.TrafficCap, &layer.Description,
		&layer.CreatedAt, &layer.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return layer, nil
}

func (r *ExperimentLayerRepository) GetAll() ([]models.ExperimentLayer, error) {
	query := `
		SELECT id, name, traffic_cap, description, created_at, updated_at
		FROM experiment_layers ORDER BY id`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var layers []models.ExperimentLayer
	for rows.Next() {
		var layer models.ExperimentLayer
		err := rows.Scan(
			&layer.ID, &layer.Name, &layer.TrafficCap, &layer.Description,
			&layer.CreatedAt, &layer.UpdatedAt)
		if err != nil {
			return nil, err
		}
		layers = append(layers, layer)
	}
	return layers, nil
}

func (r *ExperimentLayerRepository) Update(layer *models.ExperimentLayer) error {
	query := `
		UPDATE experiment_layers 
		SET name = $1, traffic_cap = $2, description = $3, updated_at = CURRENT_TIMESTAMP
		WHERE id = $4
		RETURNING updated_at`

	return r.db.QueryRow(query, layer.Name, layer.TrafficCap, layer.Description, layer.ID).
		Scan(&layer.UpdatedAt)
}

func (r *ExperimentLayerRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM experiment_layers WHERE id = $1", id)
	return err
}
