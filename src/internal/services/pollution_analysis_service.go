package services

import (
	"database/sql"
	"sort"
	"time"
	"pollution-api/src/internal/dto"
	"pollution-api/src/internal/models"
	"pollution-api/src/internal/repositories"
)

type PollutionAnalysisService struct {
	expRepo         *repositories.ExperimentRepository
	layerRepo       *repositories.ExperimentLayerRepository
	audienceRepo    *repositories.AudienceRuleRepository
	exposureRepo    *repositories.ExposureLogRepository
	pollutionRepo   *repositories.PollutionCaseRepository
}

func NewPollutionAnalysisService(
	expRepo *repositories.ExperimentRepository,
	layerRepo *repositories.ExperimentLayerRepository,
	audienceRepo *repositories.AudienceRuleRepository,
	exposureRepo *repositories.ExposureLogRepository,
	pollutionRepo *repositories.PollutionCaseRepository,
) *PollutionAnalysisService {
	return &PollutionAnalysisService{
		expRepo:       expRepo,
		layerRepo:     layerRepo,
		audienceRepo:  audienceRepo,
		exposureRepo:  exposureRepo,
		pollutionRepo: pollutionRepo,
	}
}

func (s *PollutionAnalysisService) CheckPollution(req *dto.PollutionCheckRequest) (*dto.PollutionCheckResponse, error) {
	experiments, err := s.expRepo.GetByIDs(req.ExperimentIDs)
	if err != nil {
		return nil, err
	}

	if len(experiments) < 2 {
		return &dto.PollutionCheckResponse{
			TotalCases:     0,
			PollutionCases: []dto.PollutionCaseDTO{},
		}, nil
	}

	exposureLogs, err := s.exposureRepo.GetByExperimentIDs(req.ExperimentIDs)
	if err != nil {
		return nil, err
	}

	pollutionCases := s.analyzePollution(experiments, exposureLogs)

	for i := range pollutionCases {
		pc := &models.PollutionCase{
			ExperimentID:        pollutionCases[i].ExperimentID,
			RelatedExperimentID: pollutionCases[i].RelatedExperimentID,
			Severity:            pollutionCases[i].Severity,
			Reason:              pollutionCases[i].Reason,
			Status:              "detected",
		}
		if pollutionCases[i].OverlapPercentage > 0 {
			pc.OverlapPercentage = &pollutionCases[i].OverlapPercentage
		}
		pc.AffectedUsersCount = &pollutionCases[i].AffectedUsersCount
		s.pollutionRepo.Create(pc)
	}

	highRisk := 0
	mediumRisk := 0
	lowRisk := 0
	for _, pc := range pollutionCases {
		switch pc.Severity {
		case "high":
			highRisk++
		case "medium":
			mediumRisk++
		case "low":
			lowRisk++
		}
	}

	return &dto.PollutionCheckResponse{
		TotalCases:      len(pollutionCases),
		HighRiskCases:  highRisk,
		MediumRiskCases: mediumRisk,
		LowRiskCases:    lowRisk,
		PollutionCases: pollutionCases,
	}, nil
}

func (s *PollutionAnalysisService) analyzePollution(experiments []models.Experiment, exposureLogs []models.ExposureLog) []dto.PollutionCaseDTO {
	var cases []dto.PollutionCaseDTO

	userExposures := make(map[string]map[int][]time.Time)
	for _, log := range exposureLogs {
		if userExposures[log.UserKey] == nil {
			userExposures[log.UserKey] = make(map[int][]time.Time)
		}
		userExposures[log.UserKey][log.ExperimentID] = append(
			userExposures[log.UserKey][log.ExperimentID],
			log.ExposedAt,
		)
	}

	expMap := make(map[int]models.Experiment)
	for _, exp := range experiments {
		expMap[exp.ID] = exp
	}

	for _, expTimes := range userExposures {
		var expIDs []int
		for expID := range expTimes {
			expIDs = append(expIDs, expID)
		}

		for i := 0; i < len(expIDs); i++ {
			for j := i + 1; j < len(expIDs); j++ {
				exp1 := expMap[expIDs[i]]
				exp2 := expMap[expIDs[j]]

				times1 := expTimes[expIDs[i]]
				times2 := expTimes[expIDs[j]]

				sort.Slice(times1, func(a, b int) bool { return times1[a].Before(times1[b]) })
				sort.Slice(times2, func(a, b int) bool { return times2[a].Before(times2[b]) })

				overlapCount := 0
				for _, t1 := range times1 {
					for _, t2 := range times2 {
						if t1.Sub(t2).Abs() < 24*time.Hour {
							overlapCount++
						}
					}
				}

				if overlapCount > 0 {
					severity := "low"
					reason := "用户在两个实验中有时间重叠的曝光记录"

					overlapPercent := float64(overlapCount) / float64(len(times1)+len(times2)) * 100

					if overlapPercent > 50 {
						severity = "high"
						reason = "用户在同一实验窗口内重复曝光，存在严重污染风险"
					} else if overlapPercent > 20 {
						severity = "medium"
						reason = "用户曝光时间重叠比例较高，可能存在污染"
					}

					layerSame := exp1.LayerID != nil && exp2.LayerID != nil && *exp1.LayerID == *exp2.LayerID
					audienceSame := exp1.AudienceRuleID != nil && exp2.AudienceRuleID != nil &&
						*exp1.AudienceRuleID == *exp2.AudienceRuleID

					if layerSame && audienceSame {
						severity = "high"
						reason = "实验层相同且人群规则完全相同，高风险污染"
					}

					cases = append(cases, dto.PollutionCaseDTO{
						ExperimentID:        expIDs[i],
						RelatedExperimentID: expIDs[j],
						Severity:            severity,
						Reason:              reason,
						OverlapPercentage:   overlapPercent,
						AffectedUsersCount:  1,
					})
				}
			}
		}
	}

	return cases
}

func (s *PollutionAnalysisService) CalculateConfidence(req *dto.ConfidenceScoreRequest) (*dto.ConfidenceScoreResponse, error) {
	exp, err := s.expRepo.GetByID(req.ExperimentID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, err
		}
		return nil, err
	}
	_ = exp

	exposureLogs, err := s.exposureRepo.GetByExperimentID(req.ExperimentID)
	if err != nil {
		return nil, err
	}

	var observationDays int
	if len(exposureLogs) > 0 {
		minTime := exposureLogs[0].ExposedAt
		maxTime := exposureLogs[0].ExposedAt
		for _, log := range exposureLogs {
			if log.ExposedAt.Before(minTime) {
				minTime = log.ExposedAt
			}
			if log.ExposedAt.After(maxTime) {
				maxTime = log.ExposedAt
			}
		}
		observationDays = int(maxTime.Sub(minTime).Hours() / 24)
		if observationDays == 0 {
			observationDays = 1
		}
	}

	uniqueUsers := make(map[string]bool)
	for _, log := range exposureLogs {
		uniqueUsers[log.UserKey] = true
	}
	userCount := len(uniqueUsers)

	issues := []string{}
	metricsEvaluated := []string{"样本量", "观测窗口", "曝光分布"}

	score := 100.0

	if userCount < 100 {
		score -= 30
		issues = append(issues, "样本量不足100人")
	} else if userCount < 500 {
		score -= 15
		issues = append(issues, "样本量少于500人")
	}

	if observationDays < 7 {
		score -= 25
		issues = append(issues, "观测窗口不足7天")
	} else if observationDays < 14 {
		score -= 10
		issues = append(issues, "观测窗口少于14天")
	}

	expPollutionCases, _ := s.pollutionRepo.GetByExperimentID(req.ExperimentID)
	if len(expPollutionCases) > 0 {
		highSeverityCount := 0
		for _, pc := range expPollutionCases {
			if pc.Severity == "high" {
				highSeverityCount++
			}
		}
		if highSeverityCount > 0 {
			score -= float64(highSeverityCount * 15)
			if score < 0 {
				score = 0
			}
			issues = append(issues, "存在高严重性污染案例")
		}
	}

	summary := "结论可信度评估完成"
	if score >= 80 {
		summary = "实验结论可信度较高，可信度评分较高"
	} else if score >= 60 {
		summary = "实验结论可信度中等，建议增加样本量和观测时间"
	} else {
		summary = "实验结论可信度较低，需要重新设计实验"
	}

	return &dto.ConfidenceScoreResponse{
		ExperimentID:     req.ExperimentID,
		Score:           score,
		Summary:         summary,
		MetricsEvaluated: metricsEvaluated,
		ObservationDays: observationDays,
		Issues:          issues,
	}, nil
}
