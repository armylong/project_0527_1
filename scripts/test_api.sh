#!/bin/bash

echo "=== Health Check ==="
curl -s http://localhost:8080/health | jq .

echo -e "\n=== Create Experiment Layer ==="
curl -s -X POST http://localhost:8080/api/v1/layers \
  -H "Content-Type: application/json" \
  -d '{"name": "Layer_Test", "traffic_cap": 100}' | jq .

echo -e "\n=== Get All Layers ==="
curl -s http://localhost:8080/api/v1/layers | jq .

echo -e "\n=== Create Audience Rule ==="
curl -s -X POST http://localhost:8080/api/v1/audience-rules \
  -H "Content-Type: application/json" \
  -d '{"tag": "test_users", "expression": "age > 18"}' | jq .

echo -e "\n=== Get All Audience Rules ==="
curl -s http://localhost:8080/api/v1/audience-rules | jq .

echo -e "\n=== Create Experiment ==="
curl -s -X POST http://localhost:8080/api/v1/experiments \
  -H "Content-Type: application/json" \
  -d '{"name": "Test_Experiment", "owner": "alice", "status": "draft", "layer_id": 1, "audience_rule_id": 1}' | jq .

echo -e "\n=== Get All Experiments ==="
curl -s http://localhost:8080/api/v1/experiments | jq .

echo -e "\n=== Import Exposure Logs ==="
curl -s -X POST http://localhost:8080/api/v1/exposure-logs/import \
  -H "Content-Type: application/json" \
  -d '{
    "logs": [
      {"user_key": "user001", "experiment_id": 1, "variant_group_id": 1, "exposed_at": "2024-01-15T10:00:00Z"},
      {"user_key": "user001", "experiment_id": 2, "variant_group_id": 2, "exposed_at": "2024-01-15T11:00:00Z"},
      {"user_key": "user002", "experiment_id": 1, "variant_group_id": 1, "exposed_at": "2024-01-15T10:30:00Z"},
      {"user_key": "user003", "experiment_id": 2, "variant_group_id": 2, "exposed_at": "2024-01-16T09:00:00Z"}
    ]
  }' | jq .

echo -e "\n=== Get All Exposure Logs ==="
curl -s http://localhost:8080/api/v1/exposure-logs | jq .

echo -e "\n=== Pollution Check (Core API) ==="
curl -s -X POST http://localhost:8080/api/v1/analysis/pollution-check \
  -H "Content-Type: application/json" \
  -d '{"experiment_ids": [1, 2]}' | jq .

echo -e "\n=== Confidence Score (Core API) ==="
curl -s -X POST http://localhost:8080/api/v1/analysis/confidence-score \
  -H "Content-Type: application/json" \
  -d '{"experiment_id": 1}' | jq .

echo -e "\n=== Get Risk Reports ==="
curl -s "http://localhost:8080/api/v1/analysis/risk-reports?page=1&page_size=10" | jq .
