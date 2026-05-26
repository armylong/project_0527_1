package services

import (
	"pollution-api/src/internal/dto"
	"pollution-api/src/internal/models"
	"pollution-api/src/internal/repositories"
)

type VariantGroupService struct {
	repo *repositories.VariantGroupRepository
}

func NewVariantGroupService(repo *repositories.VariantGroupRepository) *VariantGroupService {
	return &VariantGroupService{repo: repo}
}

func (s *VariantGroupService) Create(req *dto.CreateVariantGroupRequest) (*models.VariantGroup, error) {
	vg := &models.VariantGroup{
		ExperimentID: req.ExperimentID,
		Name:         req.Name,
		Ratio:        req.Ratio,
		Description:  req.Description,
	}

	if err := s.repo.Create(vg); err != nil {
		return nil, err
	}
	return vg, nil
}

func (s *VariantGroupService) GetByID(id int) (*models.VariantGroup, error) {
	return s.repo.GetByID(id)
}

func (s *VariantGroupService) GetByExperimentID(experimentID int) ([]models.VariantGroup, error) {
	return s.repo.GetByExperimentID(experimentID)
}

func (s *VariantGroupService) GetAll() ([]models.VariantGroup, error) {
	return s.repo.GetAll()
}

func (s *VariantGroupService) Update(id int, name string, ratio int, description *string) (*models.VariantGroup, error) {
	vg, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	vg.Name = name
	vg.Ratio = ratio
	vg.Description = description

	if err := s.repo.Update(vg); err != nil {
		return nil, err
	}
	return vg, nil
}

func (s *VariantGroupService) Delete(id int) error {
	return s.repo.Delete(id)
}
