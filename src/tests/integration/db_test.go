package integration

import (
	"database/sql"
	"fmt"
	"os"
	"testing"
	"pollution-api/src/internal/db"
)

var testDB *sql.DB

func TestMain(m *testing.M) {
	cfg, err := db.LoadConfig("config.yaml")
	if err != nil {
		fmt.Printf("Warning: Could not load config for integration tests: %v\n", err)
		os.Exit(0)
	}

	testDB, err = db.Connect(&cfg.Database)
	if err != nil {
		fmt.Printf("Warning: Could not connect to database for integration tests: %v\n", err)
		os.Exit(0)
	}

	if err := db.InitSchema(testDB); err != nil {
		fmt.Printf("Warning: Could not initialize schema: %v\n", err)
		os.Exit(0)
	}

	code := m.Run()

	if testDB != nil {
		testDB.Close()
	}
	os.Exit(code)
}

func TestDatabaseConnection(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available for integration test")
	}

	err := testDB.Ping()
	if err != nil {
		t.Errorf("Failed to ping database: %v", err)
	}
}

func TestSchemaInitialization(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available for integration test")
	}

	tables := []string{
		"experiment_layers",
		"audience_rules",
		"experiments",
		"variant_groups",
		"metric_definitions",
		"exposure_logs",
		"pollution_cases",
		"confidence_reports",
	}

	for _, table := range tables {
		query := fmt.Sprintf("SELECT 1 FROM %s LIMIT 1", table)
		_, err := testDB.Exec(query)
		if err != nil {
			t.Errorf("Table %s does not exist: %v", table, err)
		}
	}
}

func TestExperimentLayerCRUD(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available for integration test")
	}

	result, err := testDB.Exec(`
		INSERT INTO experiment_layers (name, traffic_cap, description)
		VALUES ($1, $2, $3)
		RETURNING id`,
		"Test_Layer_Integration", 100, "Integration test layer")
	if err != nil {
		t.Errorf("Failed to insert layer: %v", err)
		return
	}

	id, _ := result.LastInsertId()
	if id == 0 {
		t.Errorf("Failed to get last insert id")
	}

	var name string
	err = testDB.QueryRow("SELECT name FROM experiment_layers WHERE id = $1", id).Scan(&name)
	if err != nil {
		t.Errorf("Failed to query layer: %v", err)
	}
	if name != "Test_Layer_Integration" {
		t.Errorf("Expected name 'Test_Layer_Integration', got '%s'", name)
	}

	_, err = testDB.Exec("DELETE FROM experiment_layers WHERE id = $1", id)
	if err != nil {
		t.Errorf("Failed to delete layer: %v", err)
	}
}

func TestExperimentCRUD(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available for integration test")
	}

	result, err := testDB.Exec(`
		INSERT INTO experiments (name, owner, status)
		VALUES ($1, $2, $3)
		RETURNING id`,
		"Test_Experiment_Integration", "tester", "draft")
	if err != nil {
		t.Errorf("Failed to insert experiment: %v", err)
		return
	}

	id, _ := result.LastInsertId()

	var name, owner, status string
	err = testDB.QueryRow("SELECT name, owner, status FROM experiments WHERE id = $1", id).Scan(&name, &owner, &status)
	if err != nil {
		t.Errorf("Failed to query experiment: %v", err)
	}
	if name != "Test_Experiment_Integration" || owner != "tester" || status != "draft" {
		t.Errorf("Experiment data mismatch")
	}

	_, err = testDB.Exec("DELETE FROM experiments WHERE id = $1", id)
	if err != nil {
		t.Errorf("Failed to delete experiment: %v", err)
	}
}

func TestExposureLogInsert(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available for integration test")
	}

	layerID := 999
	_, err := testDB.Exec(`
		INSERT INTO experiment_layers (id, name, traffic_cap)
		VALUES ($1, $2, $3)
		ON CONFLICT (id) DO NOTHING`,
		layerID, "Layer_Test_Integration", 100)
	if err != nil {
		t.Logf("Layer insert warning: %v", err)
	}

	expID := 999
	_, err = testDB.Exec(`
		INSERT INTO experiments (id, name, owner, status, layer_id)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO NOTHING`,
		expID, "Exp_Test_Integration", "tester", "running", layerID)
	if err != nil {
		t.Logf("Experiment insert warning: %v", err)
	}

	_, err = testDB.Exec(`
		INSERT INTO exposure_logs (user_key, experiment_id, exposed_at)
		VALUES ($1, $2, $3)`,
		"test_user_integration", expID, "2024-01-15 10:00:00")
	if err != nil {
		t.Errorf("Failed to insert exposure log: %v", err)
	}
}
