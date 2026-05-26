package services

import (
	"pollution-api/src/internal/dto"
	"pollution-api/src/internal/repositories"
)

type RiskReportService struct {
	repo *repositories.PollutionCaseRepository
}

func NewRiskReportService(repo *repositories.PollutionCaseRepository) *RiskReportService {
	return &RiskReportService{repo: repo}
}

func (s *RiskReportService) Query(req *dto.RiskReportQuery) (*dto.RiskReportResponse, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	cases, total, err := s.repo.GetAll(page, pageSize)
	if err != nil {
		return nil, err
	}

	var caseDTOs []dto.PollutionCaseDTO
	for _, c := range cases {
		overlapPct := 0.0
		if c.OverlapPercentage != nil {
			overlapPct = *c.OverlapPercentage
		}
		affectedUsers := 0
		if c.AffectedUsersCount != nil {
			affectedUsers = *c.AffectedUsersCount
		}

		dtoCase := dto.PollutionCaseDTO{
			ExperimentID:        c.ExperimentID,
			RelatedExperimentID: c.RelatedExperimentID,
			Severity:            c.Severity,
			Reason:              c.Reason,
			OverlapPercentage:   overlapPct,
			AffectedUsersCount:  affectedUsers,
		}
		caseDTOs = append(caseDTOs, dtoCase)
	}

	return &dto.RiskReportResponse{
		Total: total,
		Page:  page,
		Cases: caseDTOs,
	}, nil
}
