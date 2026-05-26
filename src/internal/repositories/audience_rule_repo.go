package repositories

import (
	"database/sql"
	"pollution-api/src/internal/models"
)

type AudienceRuleRepository struct {
	db *sql.DB
}

func NewAudienceRuleRepository(db *sql.DB) *AudienceRuleRepository {
	return &AudienceRuleRepository{db: db}
}

func (r *AudienceRuleRepository) Create(rule *models.AudienceRule) error {
	query := `
		INSERT INTO audience_rules (tag, expression)
		VALUES ($1, $2)
		RETURNING id, created_at, updated_at`

	return r.db.QueryRow(query, rule.Tag, rule.Expression).
		Scan(&rule.ID, &rule.CreatedAt, &rule.UpdatedAt)
}

func (r *AudienceRuleRepository) GetByID(id int) (*models.AudienceRule, error) {
	query := `
		SELECT id, tag, expression, created_at, updated_at
		FROM audience_rules WHERE id = $1`

	rule := &models.AudienceRule{}
	err := r.db.QueryRow(query, id).Scan(
		&rule.ID, &rule.Tag, &rule.Expression, &rule.CreatedAt, &rule.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return rule, nil
}

func (r *AudienceRuleRepository) GetAll() ([]models.AudienceRule, error) {
	query := `
		SELECT id, tag, expression, created_at, updated_at
		FROM audience_rules ORDER BY id`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []models.AudienceRule
	for rows.Next() {
		var rule models.AudienceRule
		err := rows.Scan(
			&rule.ID, &rule.Tag, &rule.Expression, &rule.CreatedAt, &rule.UpdatedAt)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

func (r *AudienceRuleRepository) Update(rule *models.AudienceRule) error {
	query := `
		UPDATE audience_rules 
		SET tag = $1, expression = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $3
		RETURNING updated_at`

	return r.db.QueryRow(query, rule.Tag, rule.Expression, rule.ID).
		Scan(&rule.UpdatedAt)
}

func (r *AudienceRuleRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM audience_rules WHERE id = $1", id)
	return err
}
