package services

import (
	"pollution-api/src/internal/dto"
	"pollution-api/src/internal/models"
	"pollution-api/src/internal/repositories"
)

type MetricDefinitionService struct {
	repo *repositories.MetricDefinitionRepository
}

func NewMetricDefinitionService(repo *repositories.MetricDefinitionRepository) *MetricDefinitionService {
	return &MetricDefinitionService{repo: repo}
}

func (s *MetricDefinitionService) Create(req *dto.CreateMetricDefinitionRequest) (*models.MetricDefinition, error) {
	metric := &models.MetricDefinition{
		Name:        req.Name,
		Window:      req.Window,
		Description: req.Description,
	}

	if err := s.repo.Create(metric); err != nil {
		return nil, err
	}
	return metric, nil
}

func (s *MetricDefinitionService) GetByID(id int) (*models.MetricDefinition, error) {
	return s.repo.GetByID(id)
}

func (s *MetricDefinitionService) GetAll() ([]models.MetricDefinition, error) {
	return s.repo.GetAll()
}

func (s *MetricDefinitionService) Update(id int, name string, window int, description *string) (*models.MetricDefinition, error) {
	metric, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	metric.Name = name
	metric.Window = window
	metric.Description = description

	if err := s.repo.Update(metric); err != nil {
		return nil, err
	}
	return metric, nil
}

func (s *MetricDefinitionService) Delete(id int) error {
	return s.repo.Delete(id)
}
