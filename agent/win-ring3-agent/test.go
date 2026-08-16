package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"runtime"
	"strings"
	"time"
)

func generateHash(seed string) string {
	return "hash"
}

func getRunningProcesses() []map[string]interface{} {
	var procs []map[string]interface{}
	out, err := exec.Command("tasklist", "/FO", "CSV", "/NH").Output()
	if err == nil {
		lines := strings.Split(string(out), "\n")
		hostname, _ := os.Hostname()
		for _, line := range lines {
			if line == "" { continue }
			parts := strings.Split(line, "\",\"")
			if len(parts) > 1 {
				procName := strings.Trim(parts[0], "\"")
				pid := strings.Trim(parts[1], "\"")
				
				memStr := "0"
				if len(parts) > 4 {
					memStrRaw := strings.TrimSpace(parts[4])
					memStrRaw = strings.Trim(memStrRaw, "\"")
					memStrRaw = strings.ReplaceAll(memStrRaw, " K", "")
					memStrRaw = strings.ReplaceAll(memStrRaw, ",", "")
					memStr = memStrRaw
				}

				if procName != "" {
					procs = append(procs, map[string]interface{}{
						"agent_id": hostname,
						"pid": pid,
						"name": procName,
						"cpu": "0.1%",
						"memory_mb": memStr,
					})
				}
			}
		}
	}
	return procs
}

func main() {
	hostname, _ := os.Hostname()
	publicIP := "127.0.0.1"
	currentUser := os.Getenv("USERNAME")
	if usr, err := user.Current(); err == nil {
		currentUser = usr.Username
	}
	now := time.Now()
	startTime := time.Now()

	data := map[string]interface{}{
		"agent_id": hostname,
		"collection_timestamp": now.UTC().Format(time.RFC3339),
		"session": map[string]interface{}{
			"created_at": startTime.UTC().Format(time.RFC3339),
			"expires_at": startTime.Add(24 * time.Hour).UTC().Format(time.RFC3339),
			"user": currentUser,
			"ip": publicIP,
			"isp": "",
			"location": map[string]interface{}{
				"city": "",
				"country": "",
			},
		},
		"device": map[string]interface{}{
			"fingerprint": generateHash(hostname + "device"),
			"os": runtime.GOOS,
			"screen": "1920x1080",
			"cpu_cores": runtime.NumCPU(),
			"memory_gb": 8,
			"platform": runtime.GOARCH,
			"language": "en-US",
			"fonts": "Arial",
			"color_depth": "32-bit",
			"timezone": time.Local.String(),
			"user_agent": "Mozilla/5.0",
			"canvas_hash": generateHash(hostname + "canvas"),
			"audio_hash": generateHash(hostname + "audio"),
			"webgl_hash": generateHash(hostname + "webgl"),
			"proxy_vpn": "None",
		},
		"foreground_app": map[string]interface{}{
			"name": "chrome.exe",
			"path": "C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe",
		},
		"running_processes": getRunningProcesses(),
	}

	mockEvent := map[string]interface{}{
		"event_id":       "event-123",
		"timestamp":      "2026",
		"event_type":     "device_telemetry",
		"schema_version": "1.0.0",
		"host": map[string]interface{}{
			"hostname":   hostname,
			"os_type":    "Windows",
			"agent_id":   "agent-win-001",
		},
	}
	for k, v := range data {
		mockEvent[k] = v
	}

	jsonData, err := json.Marshal(mockEvent)
	if err != nil {
		fmt.Println("JSON Error:", err)
	} else {
		fmt.Printf("Success! Size: %d bytes\n", len(jsonData))
	}
}
