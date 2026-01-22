package logger_test

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/adamancini/replicated-sdk-explorer/internal/logger"
)

func TestLogSuccess(t *testing.T) {
	var buf bytes.Buffer
	l := logger.New(&buf)

	response := map[string]interface{}{
		"appSlug": "myapp",
		"status":  "ready",
	}

	l.LogSuccess("app/info", "app", "GET", "http://localhost:3000/api/v1/app/info", 200, 45*time.Millisecond, response)

	var logged map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &logged); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}

	if logged["api"] != "app/info" {
		t.Errorf("expected api 'app/info', got: %v", logged["api"])
	}
	if logged["api_group"] != "app" {
		t.Errorf("expected api_group 'app', got: %v", logged["api_group"])
	}
	if logged["method"] != "GET" {
		t.Errorf("expected method 'GET', got: %v", logged["method"])
	}
	if logged["url"] != "http://localhost:3000/api/v1/app/info" {
		t.Errorf("expected url, got: %v", logged["url"])
	}
	if logged["status_code"] != float64(200) {
		t.Errorf("expected status_code 200, got: %v", logged["status_code"])
	}
	if logged["duration_ms"] != float64(45) {
		t.Errorf("expected duration_ms 45, got: %v", logged["duration_ms"])
	}
	if logged["success"] != true {
		t.Errorf("expected success true, got: %v", logged["success"])
	}
	if logged["timestamp"] == nil {
		t.Error("expected timestamp to be set")
	}

	resp, ok := logged["response"].(map[string]interface{})
	if !ok {
		t.Fatal("expected response to be an object")
	}
	if resp["appSlug"] != "myapp" {
		t.Errorf("expected response.appSlug 'myapp', got: %v", resp["appSlug"])
	}
}

func TestLogError(t *testing.T) {
	var buf bytes.Buffer
	l := logger.New(&buf)

	l.LogError("license/info", "license", "GET", "http://localhost:3000/api/v1/license/info", 0, 5002*time.Millisecond, "connection refused")

	var logged map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &logged); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}

	if logged["api"] != "license/info" {
		t.Errorf("expected api 'license/info', got: %v", logged["api"])
	}
	if logged["api_group"] != "license" {
		t.Errorf("expected api_group 'license', got: %v", logged["api_group"])
	}
	if logged["success"] != false {
		t.Errorf("expected success false, got: %v", logged["success"])
	}
	if logged["error"] != "connection refused" {
		t.Errorf("expected error message, got: %v", logged["error"])
	}
	if logged["duration_ms"] != float64(5002) {
		t.Errorf("expected duration_ms 5002, got: %v", logged["duration_ms"])
	}
	// status_code should not be present or be 0 for network errors
	if statusCode, ok := logged["status_code"]; ok && statusCode != float64(0) {
		t.Errorf("expected status_code to be omitted or 0, got: %v", statusCode)
	}
}
