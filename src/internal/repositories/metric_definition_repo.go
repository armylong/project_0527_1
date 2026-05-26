package repositories

import (
	"database/sql"
	"pollution-api/src/internal/models"
)

type MetricDefinitionRepository struct {
	db *sql.DB
}

func NewMetricDefinitionRepository(db *sql.DB) *MetricDefinitionRepository {
	return &MetricDefinitionRepository{db: db}
}

func (r *MetricDefinitionRepository) Create(metric *models.MetricDefinition) error {
	query := `
		INSERT INTO metric_definitions (name, window, description)
		VALUES ($1, $2, $3)
		RETURNING id, created_at`

	return r.db.QueryRow(query, metric.Name, metric.Window, metric.Description).
		Scan(&metric.ID, &metric.CreatedAt)
}

func (r *MetricDefinitionRepository) GetByID(id int) (*models.MetricDefinition, error) {
	query := `
		SELECT id, name, window, description, created_at
		FROM metric_definitions WHERE id = $1`

	metric := &models.MetricDefinition{}
	err := r.db.QueryRow(query, id).Scan(
		&metric.ID, &metric.Name, &metric.Window, &metric.Description, &metric.CreatedAt)
	if err != nil {
		return nil, err
	}
	return metric, nil
}

func (r *MetricDefinitionRepository) GetAll() ([]models.MetricDefinition, error) {
	query := `
		SELECT id, name, window, description, created_at
		FROM metric_definitions ORDER BY id`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var metrics []models.MetricDefinition
	for rows.Next() {
		var metric models.MetricDefinition
		err := rows.Scan(
			&metric.ID, &metric.Name, &metric.Window, &metric.Description, &metric.CreatedAt)
		if err != nil {
			return nil, err
		}
		metrics = append(metrics, metric)
	}
	return metrics, nil
}

func (r *MetricDefinitionRepository) Update(metric *models.MetricDefinition) error {
	query := `
		UPDATE metric_definitions 
		SET name = $1, window = $2, description = $3
		WHERE id = $4`

	_, err := r.db.Exec(query, metric.Name, metric.Window, metric.Description, metric.ID)
	return err
}

func (r *MetricDefinitionRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM metric_definitions WHERE id = $1", id)
	return err
}
