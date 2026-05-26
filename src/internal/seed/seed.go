package seed

import (
	"database/sql"
	"fmt"
	"log"
	"time"
)

type Seeder struct {
	db *sql.DB
}

func NewSeeder(db *sql.DB) *Seeder {
	return &Seeder{db: db}
}

func (s *Seeder) Seed() error {
	log.Println("Starting seed data...")

	if err := s.seedExperimentLayers(); err != nil {
		return fmt.Errorf("failed to seed experiment layers: %w", err)
	}

	if err := s.seedAudienceRules(); err != nil {
		return fmt.Errorf("failed to seed audience rules: %w", err)
	}

	if err := s.seedExperiments(); err != nil {
		return fmt.Errorf("failed to seed experiments: %w", err)
	}

	if err := s.seedVariantGroups(); err != nil {
		return fmt.Errorf("failed to seed variant groups: %w", err)
	}

	if err := s.seedMetricDefinitions(); err != nil {
		return fmt.Errorf("failed to seed metric definitions: %w", err)
	}

	if err := s.seedExposureLogs(); err != nil {
		return fmt.Errorf("failed to seed exposure logs: %w", err)
	}

	if err := s.seedPollutionCases(); err != nil {
		return fmt.Errorf("failed to seed pollution cases: %w", err)
	}

	if err := s.seedConfidenceReports(); err != nil {
		return fmt.Errorf("failed to seed confidence reports: %w", err)
	}

	log.Println("Seed data completed successfully")
	return nil
}

func (s *Seeder) seedExperimentLayers() error {
	layers := []struct {
		name       string
		trafficCap int
		desc       string
	}{
		{"Layer_A", 100, "Primary traffic layer"},
		{"Layer_B", 80, "Secondary traffic layer"},
		{"Layer_C", 60, "Tertiary traffic layer"},
		{"Layer_D", 50, "Experimental layer"},
		{"Layer_E", 40, "Holdout layer"},
	}

	for _, l := range layers {
		_, err := s.db.Exec(`
			INSERT INTO experiment_layers (name, traffic_cap, description)
			VALUES ($1, $2, $3)
			ON CONFLICT (name) DO NOTHING`,
			l.name, l.trafficCap, l.desc)
		if err != nil {
			return err
		}
	}
	log.Printf("Seeded %d experiment layers", len(layers))
	return nil
}

func (s *Seeder) seedAudienceRules() error {
	rules := []struct {
		tag        string
		expression string
	}{
		{"all_users", "true"},
		{"new_users", "registration_date > now() - interval '30 days'"},
		{"active_users", "last_login > now() - interval '7 days'"},
		{"high_value", "total_spent > 1000"},
		{"mobile_only", "device_type = 'mobile'"},
		{"desktop_preferred", "device_type in ('desktop', 'laptop')"},
		{"age_18_25", "age between 18 and 25"},
		{"age_26_35", "age between 26 and 35"},
		{"premium_members", "membership_level = 'premium'"},
		{"beta_testers", "is_beta_tester = true"},
	}

	for _, r := range rules {
		_, err := s.db.Exec(`
			INSERT INTO audience_rules (tag, expression)
			VALUES ($1, $2)
			ON CONFLICT DO NOTHING`,
			r.tag, r.expression)
		if err != nil {
			return err
		}
	}
	log.Printf("Seeded %d audience rules", len(rules))
	return nil
}

func (s *Seeder) seedExperiments() error {
	experiments := []struct {
		name            string
		owner           string
		status          string
		layerID         int
		audienceRuleID  int
		description     string
		startDate       string
		endDate         string
	}{
		{"Exp_Normal_A", "alice", "completed", 1, 1, "Normal experiment A - no pollution", "2024-01-01", "2024-01-30"},
		{"Exp_Normal_B", "bob", "completed", 1, 2, "Normal experiment B - new users", "2024-02-01", "2024-02-28"},
		{"Exp_Normal_C", "charlie", "running", 2, 3, "Normal experiment C - active users", "2024-03-01", "2024-03-31"},
		{"Exp_Overlap_D", "david", "running", 1, 1, "Overlapping experiment D - same layer", "2024-01-15", "2024-02-15"},
		{"Exp_Overlap_E", "eve", "running", 1, 1, "Overlapping experiment E - same layer and audience", "2024-02-01", "2024-03-01"},
		{"Exp_Pollution_F", "frank", "completed", 2, 4, "Pollution case F - high value users", "2024-01-10", "2024-02-10"},
		{"Exp_Pollution_G", "grace", "completed", 2, 4, "Pollution case G - same as F", "2024-02-05", "2024-03-05"},
		{"Exp_Low_Confidence_H", "henry", "draft", 3, 5, "Low confidence - short window", "2024-03-15", "2024-03-20"},
		{"Exp_Mixed_I", "iris", "running", 1, 6, "Mixed device experiment", "2024-03-01", "2024-04-15"},
		{"Exp_Mixed_J", "jack", "running", 1, 7, "Age targeted experiment", "2024-03-10", "2024-04-10"},
	}

	for _, e := range experiments {
		startDate, _ := time.Parse("2006-01-02", e.startDate)
		endDate, _ := time.Parse("2006-01-02", e.endDate)
		_, err := s.db.Exec(`
			INSERT INTO experiments (name, owner, status, layer_id, audience_rule_id, description, start_date, end_date)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT DO NOTHING`,
			e.name, e.owner, e.status, e.layerID, e.audienceRuleID, e.description, startDate, endDate)
		if err != nil {
			return err
		}
	}
	log.Printf("Seeded %d experiments", len(experiments))
	return nil
}

func (s *Seeder) seedVariantGroups() error {
	groups := []struct {
		experimentID int
		name         string
		ratio        int
		desc         string
	}{
		{1, "control", 50, "Control group"},
		{1, "treatment_a", 50, "Treatment A"},
		{2, "control", 50, "Control group"},
		{2, "treatment_b", 50, "Treatment B"},
		{3, "control", 30, "Control group"},
		{3, "variant_x", 35, "Variant X"},
		{3, "variant_y", 35, "Variant Y"},
		{4, "control", 50, "Control group"},
		{4, "test_group", 50, "Test group"},
		{5, "control", 50, "Control group"},
		{5, "treatment_c", 50, "Treatment C"},
		{6, "control", 50, "Control group"},
		{6, "premium_offer", 50, "Premium offer"},
		{7, "control", 50, "Control group"},
		{7, "premium_test", 50, "Premium test"},
		{8, "control", 50, "Control group"},
		{8, "short_test", 50, "Short duration test"},
		{9, "desktop", 60, "Desktop users"},
		{9, "mobile", 40, "Mobile users"},
		{10, "age_18_25", 50, "Age 18-25"},
		{10, "age_26_35", 50, "Age 26-35"},
	}

	for _, g := range groups {
		_, err := s.db.Exec(`
			INSERT INTO variant_groups (experiment_id, name, ratio, description)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT DO NOTHING`,
			g.experimentID, g.name, g.ratio, g.desc)
		if err != nil {
			return err
		}
	}
	log.Printf("Seeded %d variant groups", len(groups))
	return nil
}

func (s *Seeder) seedMetricDefinitions() error {
	metrics := []struct {
		name string
		window int
		desc string
	}{
		{"conversion_rate", 14, "Conversion rate over 14 days"},
		{"retention_rate", 30, "Retention rate over 30 days"},
		{"revenue_per_user", 7, "Revenue per user over 7 days"},
		{"engagement_score", 7, "Engagement score over 7 days"},
		{"click_through_rate", 7, "Click through rate over 7 days"},
	}

	for _, m := range metrics {
		_, err := s.db.Exec(`
			INSERT INTO metric_definitions (name, window, description)
			VALUES ($1, $2, $3)
			ON CONFLICT (name) DO NOTHING`,
			m.name, m.window, m.desc)
		if err != nil {
			return err
		}
	}
	log.Printf("Seeded %d metric definitions", len(metrics))
	return nil
}

func (s *Seeder) seedExposureLogs() error {
	baseTime := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)

	users := []string{"user001", "user002", "user003", "user004", "user005",
		"user006", "user007", "user008", "user009", "user010",
		"user011", "user012", "user013", "user014", "user015",
		"user016", "user017", "user018", "user019", "user020"}

	normalLogs := []struct {
		userKey      string
		experimentID int
		dayOffset    int
	}{
		{"user001", 1, 0}, {"user001", 1, 1}, {"user001", 1, 2},
		{"user002", 1, 0}, {"user002", 1, 1},
		{"user003", 2, 5}, {"user003", 2, 6}, {"user003", 2, 7},
		{"user004", 2, 5}, {"user004", 2, 6},
		{"user005", 3, 10}, {"user005", 3, 11}, {"user005", 3, 12},
		{"user006", 3, 10}, {"user006", 3, 11},
	}

	for _, log := range normalLogs {
		exposedAt := baseTime.AddDate(0, 0, log.dayOffset)
		_, err := s.db.Exec(`
			INSERT INTO exposure_logs (user_key, experiment_id, variant_group_id, exposed_at)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT DO NOTHING`,
			log.userKey, log.experimentID, 1, exposedAt)
		if err != nil {
			return err
		}
	}

	overlapLogs := []struct {
		userKey      string
		experimentID int
		dayOffset    int
	}{
		{"user007", 4, 0}, {"user007", 4, 1}, {"user007", 4, 2},
		{"user007", 5, 0}, {"user007", 5, 1}, {"user007", 5, 2},
		{"user008", 4, 3}, {"user008", 4, 4},
		{"user008", 5, 3}, {"user008", 5, 4},
		{"user009", 6, 5}, {"user009", 6, 6},
		{"user009", 7, 8}, {"user009", 7, 9},
		{"user010", 6, 5}, {"user010", 6, 6}, {"user010", 6, 7},
		{"user010", 7, 8}, {"user010", 7, 9}, {"user010", 7, 10},
	}

	vgID := 8
	for _, log := range overlapLogs {
		exposedAt := baseTime.AddDate(0, 0, log.dayOffset)
		_, err := s.db.Exec(`
			INSERT INTO exposure_logs (user_key, experiment_id, variant_group_id, exposed_at)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT DO NOTHING`,
			log.userKey, log.experimentID, vgID, exposedAt)
		if err != nil {
			return err
		}
		vgID++
	}

	for i := 11; i <= 20; i++ {
		userKey := users[i-1]
		exposedAt := baseTime.AddDate(0, 0, i)
		_, err := s.db.Exec(`
			INSERT INTO exposure_logs (user_key, experiment_id, variant_group_id, exposed_at)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT DO NOTHING`,
			userKey, 9, 17, exposedAt)
		if err != nil {
			return err
		}
	}

	log.Println("Seeded exposure logs")
	return nil
}

func (s *Seeder) seedPollutionCases() error {
	cases := []struct {
		experimentID          int
		relatedExperimentID   int
		severity              string
		reason                string
		overlapPercentage     float64
		affectedUsersCount    int
		status                string
	}{
		{4, 5, "high", "实验层相同且人群规则完全相同，高风险污染", 85.5, 2, "detected"},
		{6, 7, "medium", "实验窗口重叠，用户曝光时间重叠比例较高", 45.0, 2, "detected"},
		{4, 1, "low", "用户在同一实验窗口内有少量重叠曝光", 15.0, 1, "detected"},
		{9, 10, "medium", "实验窗口部分重叠，存在潜在污染风险", 35.0, 3, "detected"},
	}

	for _, c := range cases {
		_, err := s.db.Exec(`
			INSERT INTO pollution_cases (experiment_id, related_experiment_id, severity, reason, overlap_percentage, affected_users_count, status)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT DO NOTHING`,
			c.experimentID, c.relatedExperimentID, c.severity, c.reason, c.overlapPercentage, c.affectedUsersCount, c.status)
		if err != nil {
			return err
		}
	}
	log.Printf("Seeded %d pollution cases", len(cases))
	return nil
}

func (s *Seeder) seedConfidenceReports() error {
	reports := []struct {
		experimentID      int
		score             float64
		summary           string
		metricsEvaluated  string
		observationDays   int
		issues            string
	}{
		{1, 85.0, "实验结论可信度较高，样本量充足，观测窗口足够", "样本量,观测窗口,曝光分布", 30, ""},
		{2, 78.5, "实验结论可信度中等，样本量基本满足要求", "样本量,观测窗口", 28, "样本量略少"},
		{3, 92.0, "实验结论可信度很高，样本量充足，观测窗口充分", "样本量,观测窗口,曝光分布", 31, ""},
		{6, 45.0, "实验结论可信度较低，存在污染案例", "样本量,观测窗口,污染案例", 31, "存在高严重性污染案例"},
		{7, 50.0, "实验结论可信度较低，观测窗口不足且存在污染", "样本量,观测窗口,污染案例", 29, "存在高严重性污染案例,观测窗口不足"},
		{8, 35.0, "实验结论可信度很低，观测窗口严重不足", "样本量,观测窗口", 5, "观测窗口不足7天,样本量少于100人"},
	}

	for _, r := range reports {
		_, err := s.db.Exec(`
			INSERT INTO confidence_reports (experiment_id, score, summary, metrics_evaluated, observation_days, issues)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT DO NOTHING`,
			r.experimentID, r.score, r.summary, r.metricsEvaluated, r.observationDays, r.issues)
		if err != nil {
			return err
		}
	}
	log.Printf("Seeded %d confidence reports", len(reports))
	return nil
}
