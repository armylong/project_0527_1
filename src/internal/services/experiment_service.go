package services

import (
	"pollution-api/src/internal/dto"
	"pollution-api/src/internal/models"
	"pollution-api/src/internal/repositories"
)

type ExperimentService struct {
	repo *repositories.ExperimentRepository
}

func NewExperimentService(repo *repositories.ExperimentRepository) *ExperimentService {
	return &ExperimentService{repo: repo}
}

func (s *ExperimentService) Create(req *dto.CreateExperimentRequest) (*models.Experiment, error) {
	exp := &models.Experiment{
		Name:           req.Name,
		Owner:          req.Owner,
		Status:         req.Status,
		LayerID:        req.LayerID,
		AudienceRuleID: req.AudienceRuleID,
		Description:    req.Description,
		StartDate:      req.StartDate,
		EndDate:        req.EndDate,
	}
	if exp.Status == "" {
		exp.Status = "draft"
	}

	if err := s.repo.Create(exp); err != nil {
		return nil, err
	}
	return exp, nil
}

func (s *ExperimentService) GetByID(id int) (*models.Experiment, error) {
	return s.repo.GetByID(id)
}

func (s *ExperimentService) GetAll() ([]models.Experiment, error) {
	return s.repo.GetAll()
}

func (s *ExperimentService) Update(id int, req *dto.UpdateExperimentRequest) (*models.Experiment, error) {
	exp, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		exp.Name = *req.Name
	}
	if req.Status != nil {
		exp.Status = *req.Status
	}
	if req.LayerID != nil {
		exp.LayerID = req.LayerID
	}
	if req.AudienceRuleID != nil {
		exp.AudienceRuleID = req.AudienceRuleID
	}
	if req.Description != nil {
		exp.Description = req.Description
	}
	if req.StartDate != nil {
		exp.StartDate = req.StartDate
	}
	if req.EndDate != nil {
		exp.EndDate = req.EndDate
	}

	if err := s.repo.Update(exp); err != nil {
		return nil, err
	}
	return exp, nil
}

func (s *ExperimentService) Delete(id int) error {
	return s.repo.Delete(id)
}

func (s *ExperimentService) GetByIDs(ids []int) ([]models.Experiment, error) {
	return s.repo.GetByIDs(ids)
}
