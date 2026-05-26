package services

import (
	"pollution-api/src/internal/dto"
	"pollution-api/src/internal/models"
	"pollution-api/src/internal/repositories"
)

type AudienceRuleService struct {
	repo *repositories.AudienceRuleRepository
}

func NewAudienceRuleService(repo *repositories.AudienceRuleRepository) *AudienceRuleService {
	return &AudienceRuleService{repo: repo}
}

func (s *AudienceRuleService) Create(req *dto.CreateAudienceRuleRequest) (*models.AudienceRule, error) {
	rule := &models.AudienceRule{
		Tag:        req.Tag,
		Expression: req.Expression,
	}

	if err := s.repo.Create(rule); err != nil {
		return nil, err
	}
	return rule, nil
}

func (s *AudienceRuleService) GetByID(id int) (*models.AudienceRule, error) {
	return s.repo.GetByID(id)
}

func (s *AudienceRuleService) GetAll() ([]models.AudienceRule, error) {
	return s.repo.GetAll()
}

func (s *AudienceRuleService) Update(id int, req *dto.UpdateAudienceRuleRequest) (*models.AudienceRule, error) {
	rule, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Tag != nil {
		rule.Tag = *req.Tag
	}
	if req.Expression != nil {
		rule.Expression = *req.Expression
	}

	if err := s.repo.Update(rule); err != nil {
		return nil, err
	}
	return rule, nil
}

func (s *AudienceRuleService) Delete(id int) error {
	return s.repo.Delete(id)
}
