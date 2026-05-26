package services

import (
	"pollution-api/src/internal/dto"
	"pollution-api/src/internal/models"
	"pollution-api/src/internal/repositories"
)

type ExperimentLayerService struct {
	repo *repositories.ExperimentLayerRepository
}

func NewExperimentLayerService(repo *repositories.ExperimentLayerRepository) *ExperimentLayerService {
	return &ExperimentLayerService{repo: repo}
}

func (s *ExperimentLayerService) Create(req *dto.CreateExperimentLayerRequest) (*models.ExperimentLayer, error) {
	layer := &models.ExperimentLayer{
		Name:       req.Name,
		TrafficCap: req.TrafficCap,
		Description: req.Description,
	}
	if layer.TrafficCap == 0 {
		layer.TrafficCap = 100
	}

	if err := s.repo.Create(layer); err != nil {
		return nil, err
	}
	return layer, nil
}

func (s *ExperimentLayerService) GetByID(id int) (*models.ExperimentLayer, error) {
	return s.repo.GetByID(id)
}

func (s *ExperimentLayerService) GetAll() ([]models.ExperimentLayer, error) {
	return s.repo.GetAll()
}

func (s *ExperimentLayerService) Update(id int, req *dto.UpdateExperimentLayerRequest) (*models.ExperimentLayer, error) {
	layer, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		layer.Name = *req.Name
	}
	if req.TrafficCap != nil {
		layer.TrafficCap = *req.TrafficCap
	}
	if req.Description != nil {
		layer.Description = req.Description
	}

	if err := s.repo.Update(layer); err != nil {
		return nil, err
	}
	return layer, nil
}

func (s *ExperimentLayerService) Delete(id int) error {
	return s.repo.Delete(id)
}
