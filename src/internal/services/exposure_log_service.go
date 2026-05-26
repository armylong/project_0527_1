package services

import (
	"time"
	"pollution-api/src/internal/dto"
	"pollution-api/src/internal/models"
	"pollution-api/src/internal/repositories"
)

type ExposureLogService struct {
	repo *repositories.ExposureLogRepository
}

func NewExposureLogService(repo *repositories.ExposureLogRepository) *ExposureLogService {
	return &ExposureLogService{repo: repo}
}

func (s *ExposureLogService) Import(req *dto.ImportExposureLogRequest) ([]models.ExposureLog, error) {
	logs := make([]models.ExposureLog, 0, len(req.Logs))

	for _, input := range req.Logs {
		exposedAt, err := time.Parse(time.RFC3339, input.ExposedAt)
		if err != nil {
			exposedAt, err = time.Parse("2006-01-02T15:04:05Z", input.ExposedAt)
			if err != nil {
				exposedAt = time.Now()
			}
		}

		log := models.ExposureLog{
			UserKey:        input.UserKey,
			ExperimentID:   input.ExperimentID,
			VariantGroupID: input.VariantGroupID,
			ExposedAt:      exposedAt,
		}
		logs = append(logs, log)
	}

	if err := s.repo.BatchCreate(logs); err != nil {
		return nil, err
	}
	return logs, nil
}

func (s *ExposureLogService) GetByExperimentID(experimentID int) ([]models.ExposureLog, error) {
	return s.repo.GetByExperimentID(experimentID)
}

func (s *ExposureLogService) GetByUserKey(userKey string) ([]models.ExposureLog, error) {
	return s.repo.GetByUserKey(userKey)
}

func (s *ExposureLogService) GetByExperimentIDs(experimentIDs []int) ([]models.ExposureLog, error) {
	return s.repo.GetByExperimentIDs(experimentIDs)
}

func (s *ExposureLogService) GetAll() ([]models.ExposureLog, error) {
	return s.repo.GetAll()
}

func (s *ExposureLogService) DeleteByExperimentID(experimentID int) error {
	return s.repo.DeleteByExperimentID(experimentID)
}
