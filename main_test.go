package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Helper to reset the global devices map before each test
func setupTestDevice() string {
	devices = make(map[string]*DeviceStats)
	deviceID := "test-device"
	devices[deviceID] = &DeviceStats{}
	return deviceID
}

func TestHeartbeatHandler(t *testing.T) {
	deviceID := setupTestDevice()

	hb := Heartbeat{SentAt: time.Now()}
	body, _ := json.Marshal(hb)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/devices/"+deviceID+"/heartbeat", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	heartbeatHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("expected status 204, got %d", resp.StatusCode)
	}

	dev := devices[deviceID]
	if dev.HeartbeatCount != 1 {
		t.Errorf("expected 1 heartbeat, got %d", dev.HeartbeatCount)
	}
}

func TestUploadStatHandler(t *testing.T) {
	deviceID := setupTestDevice()

	stat := UploadStat{
		SentAt:     time.Now(),
		UploadTime: int64(2 * time.Second), // simulate 2s upload
	}
	body, _ := json.Marshal(stat)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/devices/"+deviceID+"/stats", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	uploadStatHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("expected status 204, got %d", resp.StatusCode)
	}

	dev := devices[deviceID]
	if len(dev.Uploads) != 1 {
		t.Errorf("expected 1 upload stat, got %d", len(dev.Uploads))
	}
}

func TestGetStatsHandler(t *testing.T) {
	deviceID := setupTestDevice()

	// simulate two heartbeats 1 minute apart
	dev := devices[deviceID]
	now := time.Now()
	dev.FirstHeartbeat = now
	dev.LastHeartbeat = now.Add(time.Minute)
	dev.HeartbeatCount = 2

	// simulate upload times
	dev.Uploads = []int64{int64(2 * time.Second), int64(4 * time.Second)}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/devices/"+deviceID+"/stats", nil)
	w := httptest.NewRecorder()

	getStatsHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	uptime, ok := result["uptime"].(float64)
	if !ok || uptime <= 0 {
		t.Errorf("expected positive uptime, got %v", result["uptime"])
	}

	avgUpload, ok := result["avg_upload_time"].(string)
	if !ok || avgUpload == "" {
		t.Errorf("expected avg_upload_time string, got %v", result["avg_upload_time"])
	}
}
