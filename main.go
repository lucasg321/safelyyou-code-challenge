package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type Heartbeat struct {
	SentAt time.Time `json:"sent_at"`
}

type UploadStat struct {
	SentAt     time.Time `json:"sent_at"`
	UploadTime int64     `json:"upload_time"`
}

type DeviceStats struct {
	sync.Mutex
	FirstHeartbeat time.Time
	LastHeartbeat  time.Time
	HeartbeatCount int
	Uploads        []int64
}

// In-memory map: device_id -> DeviceStats
var devices = make(map[string]*DeviceStats)

// Load devices.csv
func loadDevices(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return err
	}

	for i, record := range records {
		if i == 0 {
			continue // skip header
		}
		deviceID := record[0]
		devices[deviceID] = &DeviceStats{}
	}

	return nil
}

// POST /devices/{device_id}/heartbeat
func heartbeatHandler(w http.ResponseWriter, r *http.Request) {
	body, _ := ioutil.ReadAll(r.Body)
	fmt.Println("DEBUG BODY:", string(body))

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	deviceID := strings.TrimPrefix(r.URL.Path, "/api/v1/devices/")
	deviceID = strings.TrimSuffix(deviceID, "/heartbeat")

	dev, ok := devices[deviceID]
	if !ok {
		http.Error(w, "Unknown device_id", http.StatusBadRequest)
		return
	}

	var hb Heartbeat
	if err := json.Unmarshal(body, &hb); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	dev.Lock()
	defer dev.Unlock()
	if dev.HeartbeatCount == 0 {
		dev.FirstHeartbeat = hb.SentAt
	}
	dev.LastHeartbeat = hb.SentAt
	dev.HeartbeatCount++

	w.WriteHeader(http.StatusNoContent)
}

// POST /devices/{device_id}/stats
func uploadStatHandler(w http.ResponseWriter, r *http.Request) {
	body, _ := ioutil.ReadAll(r.Body)
	fmt.Println("DEBUG BODY:", string(body))

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	deviceID := strings.TrimPrefix(r.URL.Path, "/api/v1/devices/")
	deviceID = strings.TrimSuffix(deviceID, "/stats")

	dev, ok := devices[deviceID]
	if !ok {
		http.Error(w, "Unknown device_id", http.StatusBadRequest)
		return
	}

	var upload UploadStat
	if err := json.Unmarshal(body, &upload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	dev.Lock()
	dev.Uploads = append(dev.Uploads, upload.UploadTime)
	dev.Unlock()

	w.WriteHeader(http.StatusNoContent)
}

// GET /devices/{device_id}/stats
func getStatsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	deviceID := strings.TrimPrefix(r.URL.Path, "/api/v1/devices/")
	deviceID = strings.TrimSuffix(deviceID, "/stats")

	dev, ok := devices[deviceID]
	if !ok {
		http.Error(w, "Unknown device_id", http.StatusNotFound)
		return
	}

	dev.Lock()
	defer dev.Unlock()

	// Calculate uptime
	uptime := 0.0
	if dev.HeartbeatCount >= 2 {
		minutes := dev.LastHeartbeat.Sub(dev.FirstHeartbeat).Minutes()
		if minutes > 0 {
			uptime = (float64(dev.HeartbeatCount) / minutes) * 100
		}
	}

	// Calculate average upload time
	var avgUploadStr string
	if len(dev.Uploads) > 0 {
		sum := int64(0)
		for _, v := range dev.Uploads {
			sum += v
		}
		avg := sum / int64(len(dev.Uploads))
		avgUploadStr = time.Duration(avg).String()
	}

	result := map[string]interface{}{
		"uptime":          uptime,
		"avg_upload_time": avgUploadStr,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("[HIT] %s %s\n", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func main() {
	if err := loadDevices("devices.csv"); err != nil {
		log.Fatalf("Failed to load devices.csv: %v", err)
	}

	port := ":6733"
	log.Printf("Server running on http://localhost%s\n", port)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/devices/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/heartbeat") {
			heartbeatHandler(w, r)
		} else if strings.HasSuffix(r.URL.Path, "/stats") {
			if r.Method == http.MethodPost {
				uploadStatHandler(w, r)
			} else if r.Method == http.MethodGet {
				getStatsHandler(w, r)
			} else {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			}
		} else {
			http.NotFound(w, r)
		}
	})

	log.Fatal(http.ListenAndServe(port, loggingMiddleware(mux)))
}
