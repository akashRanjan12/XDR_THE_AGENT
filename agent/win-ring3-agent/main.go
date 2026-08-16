package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"math"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

var (
	ingestionURL string
	managerIPStr string
	hostname string
	eventQueue []map[string]interface{}
	queueMutex sync.Mutex
	isOffline bool = false
	startTime = time.Now()

	// Cached hardware properties
	cachedMemoryGB int
	cachedScreen string
	cachedColor string
	cachedFonts string
	cachedLanguage string
)

func init() {
	var err error
	hostname, err = os.Hostname()
	if err != nil {
		hostname = "UNKNOWN-HOST"
	}
}

func initHardwareCache() {
	cachedMemoryGB = getDeviceMemoryGB()
	cachedScreen = getScreenResolution()
	cachedColor = getColorDepth()
	cachedFonts = getFonts()
	cachedLanguage = getSystemLanguage()
}

func sendEvent(eventType string, data map[string]interface{}) {
	eventID := fmt.Sprintf("event-%d", time.Now().UnixNano())
	timestamp := time.Now().UTC().Format(time.RFC3339)

	mockEvent := map[string]interface{}{
		"event_id":       eventID,
		"timestamp":      timestamp,
		"event_type":     eventType,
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

	queueMutex.Lock()
	eventQueue = append(eventQueue, mockEvent)
	if len(eventQueue) > 5000 {
		eventQueue = eventQueue[1:]
	}
	queueMutex.Unlock()
}

func processQueue() {
	for {
		queueMutex.Lock()
		if len(eventQueue) == 0 {
			queueMutex.Unlock()
			time.Sleep(2 * time.Second)
			continue
		}

		eventsToProcess := make([]map[string]interface{}, len(eventQueue))
		copy(eventsToProcess, eventQueue)
		queueMutex.Unlock()

		client := &http.Client{Timeout: 5 * time.Second}
		successCount := 0
		for _, event := range eventsToProcess {
			jsonData, err := json.Marshal(event)
			if err != nil {
				log.Println("Error marshalling event:", err)
				continue
			}

			resp, err := client.Post(ingestionURL, "application/json", bytes.NewBuffer(jsonData))
			if err != nil {
				if !isOffline {
					log.Printf("Manager offline or unreachable. Buffering telemetry locally...")
					isOffline = true
				}
				break
			} else {
				if isOffline {
					log.Printf("Reconnected to Manager! Flushing buffered telemetry...")
					isOffline = false
				}
				resp.Body.Close()
				successCount++
			}
		}

		if successCount > 0 {
			queueMutex.Lock()
			eventQueue = eventQueue[successCount:]
			queueMutex.Unlock()
		}
		time.Sleep(2 * time.Second)
	}
}

func monitorFiles(dirPath string) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Close()

	err = watcher.Add(dirPath)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Started monitoring directory: %s", dirPath)

	var fileEvents []time.Time

	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			if event.Op&fsnotify.Create == fsnotify.Create || event.Op&fsnotify.Write == fsnotify.Write {
				// Behavioral Tracker
				now := time.Now()
				
				// Clean up old timestamps (older than 2 seconds)
				var recent []time.Time
				for _, t := range fileEvents {
					if now.Sub(t) < 2*time.Second {
						recent = append(recent, t)
					}
				}
				recent = append(recent, now)
				fileEvents = recent

				if len(fileEvents) > 3 {
					// Velocity threshold exceeded! Ransomware behavior
					data := map[string]interface{}{
						"behavior": map[string]interface{}{
							"type": "mass_file_modification",
							"count": len(fileEvents),
							"window_sec": 2,
						},
						"raw": `{"ProviderName":"Genuine-Agent-BehaviorMon","Action":"Ransomware-Velocity"}`,
					}
					sendEvent("behavior_ransomware", data)
					fileEvents = nil // Reset to avoid spam
				}

				// AI Static Analysis & Hashing (Run concurrently so we don't block behavior tracking)
				go func(filePath string, opStr string) {
					time.Sleep(500 * time.Millisecond)
					hash, size, entropy := analyzeFile(filePath)
					if hash != "" {
						data := map[string]interface{}{
							"file": map[string]interface{}{
								"path":        filePath,
								"hash_sha256": hash,
								"size":        size,
								"entropy":     entropy,
							},
							"raw": fmt.Sprintf(`{"ProviderName":"Genuine-Agent-FileMon","Action":"%s"}`, opStr),
						}
						sendEvent("file_creation", data)
					}
				}(event.Name, event.Op.String())
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			log.Println("error:", err)
		}
	}
}

func analyzeFile(filePath string) (string, int64, float64) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", 0, 0
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || info.IsDir() {
		return "", 0, 0
	}

	h := sha256.New()
	var byteCounts [256]int
	totalBytes := 0

	buf := make([]byte, 4096)
	for {
		n, err := f.Read(buf)
		if n > 0 {
			h.Write(buf[:n])
			for i := 0; i < n; i++ {
				byteCounts[buf[i]]++
				totalBytes++
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", 0, 0
		}
	}

	// Calculate Shannon Entropy
	var entropy float64
	if totalBytes > 0 {
		for i := 0; i < 256; i++ {
			if byteCounts[i] > 0 {
				p := float64(byteCounts[i]) / float64(totalBytes)
				entropy -= p * math.Log2(p)
			}
		}
	}

	return hex.EncodeToString(h.Sum(nil)), info.Size(), entropy
}

func monitorNetwork() {
	// Simple regex to match netstat output
	// Example: TCP    192.168.1.5:54321    8.8.8.8:443      ESTABLISHED
	re := regexp.MustCompile(`TCP\s+[\d\.]+:(\d+)\s+([\d\.]+):(\d+)\s+ESTABLISHED`)
	
	seenConnections := make(map[string]bool)

	for {
		cmd := exec.Command("netstat", "-n")
		out, err := cmd.Output()
		if err == nil {
			lines := strings.Split(string(out), "\n")
			for _, line := range lines {
				matches := re.FindStringSubmatch(line)
				if len(matches) == 4 {
					destIP := matches[2]
					destPort := matches[3]

					// Ignore loopback and local network roughly
					if destIP == "127.0.0.1" || strings.HasPrefix(destIP, "192.168.") || strings.HasPrefix(destIP, "10.") {
						continue
					}

					connID := fmt.Sprintf("%s:%s", destIP, destPort)
					if !seenConnections[connID] {
						seenConnections[connID] = true
						
						data := map[string]interface{}{
							"connection": map[string]interface{}{
								"direction": "outbound",
								"protocol":  "tcp",
								"dest_ip":   destIP,
								"dest_port": destPort,
							},
							"raw": `{"ProviderName":"Genuine-Agent-NetMon","Action":"ESTABLISHED"}`,
						}
						sendEvent("network_connect", data)
					}
				}
			}
		}
		time.Sleep(10 * time.Second)
	}
}

func monitorProcesses() {
	seenProcesses := make(map[string]bool)
	for {
		out, err := exec.Command("tasklist", "/FO", "CSV", "/NH").Output()
		if err == nil {
			lines := strings.Split(string(out), "\n")
			for _, line := range lines {
				if line == "" { continue }
				parts := strings.Split(line, "\",\"")
				if len(parts) > 1 {
					procName := strings.Trim(parts[0], "\"")
					pidStr := strings.Trim(parts[1], "\"")
					
					// Ignore agent's own polling processes
					if strings.ToLower(procName) == "tasklist.exe" || strings.ToLower(procName) == "conhost.exe" {
						continue
					}
					
					memStr := "0"
					if len(parts) > 4 {
						memStrRaw := strings.TrimSpace(parts[4])
						memStrRaw = strings.Trim(memStrRaw, "\"")
						memStrRaw = strings.ReplaceAll(memStrRaw, " K", "")
						memStrRaw = strings.ReplaceAll(memStrRaw, ",", "")
						memStr = memStrRaw
					}

					if procName != "" && !seenProcesses[pidStr] {
						seenProcesses[pidStr] = true
						hostname, _ := os.Hostname()
						data := map[string]interface{}{
							"agent_id": hostname,
							"process": map[string]interface{}{
								"name": procName,
								"action": "started",
								"pid": pidStr,
								"memory_mb": memStr,
								"cpu": "0.1%",
							},
						}
						sendEvent("process_creation", data)
					}
				}
			}
		}
		time.Sleep(2 * time.Second)
	}
}

func sendHeartbeat() {
	for {
		data := map[string]interface{}{
			"heartbeat": map[string]interface{}{
				"status": "online",
				"uptime_seconds": time.Since(startTime).Seconds(),
			},
			"raw": `{"ProviderName":"Genuine-Agent-Heartbeat","Action":"Ping"}`,
		}
		sendEvent("host_heartbeat", data)
		time.Sleep(10 * time.Second)
	}
}

func getPublicIP() string {
	resp, err := http.Get("https://api.ipify.org")
	if err != nil { return "127.0.0.1" }
	defer resp.Body.Close()
	ip, _ := ioutil.ReadAll(resp.Body)
	return string(ip)
}

func generateHash(seed string) string {
	h := sha256.New()
	h.Write([]byte(seed))
	return hex.EncodeToString(h.Sum(nil))[:16]
}

func getPowerShellOutput(command string) string {
	cmd := exec.Command("powershell", "-NoProfile", "-Command", command)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func getDeviceMemoryGB() int {
	out := getPowerShellOutput("[Math]::Round((Get-CimInstance Win32_ComputerSystem).TotalPhysicalMemory / 1GB)")
	mem, err := strconv.Atoi(out)
	if err != nil {
		return 8
	}
	return mem
}

func getScreenResolution() string {
	out := getPowerShellOutput("(Get-CimInstance Win32_VideoController | Select-Object -First 1).CurrentHorizontalResolution.ToString() + 'x' + (Get-CimInstance Win32_VideoController | Select-Object -First 1).CurrentVerticalResolution.ToString()")
	if out == "x" || out == "" {
		return "1920x1080"
	}
	return out
}

func getColorDepth() string {
	out := getPowerShellOutput("(Get-CimInstance Win32_VideoController | Select-Object -First 1).CurrentBitsPerPixel.ToString() + '-bit'")
	if out == "-bit" || out == "" {
		return "32-bit"
	}
	return out
}

func getFonts() string {
	out := getPowerShellOutput("((Get-ChildItem -Path C:\\Windows\\Fonts\\*.ttf | Select-Object -First 15).BaseName) -join ','")
	if out == "" {
		return "Arial,Verdana,Tahoma"
	}
	return out
}

func getSystemLanguage() string {
	out := getPowerShellOutput("(Get-Culture).Name")
	if out == "" {
		return "en-US"
	}
	return out
}

func sendDeviceTelemetry() {
	hostname, _ := os.Hostname()
	publicIP := "127.0.0.1" // Default fast fallback
	
	// Fetch real IP asynchronously so it doesn't block the first rapid heartbeat
	go func() {
		realIP := getPublicIP()
		if realIP != "" {
			publicIP = realIP
		}
	}()

	currentUser := os.Getenv("USERNAME")
	if usr, err := user.Current(); err == nil {
		currentUser = usr.Username
	}

	for {
		now := time.Now()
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
				"screen": cachedScreen,
				"cpu_cores": runtime.NumCPU(),
				"memory_gb": cachedMemoryGB,
				"platform": runtime.GOARCH,
				"language": cachedLanguage,
				"fonts": cachedFonts,
				"color_depth": cachedColor,
				"timezone": time.Local.String(),
				"user_agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/115.0.0.0 Safari/537.36",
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
		sendEvent("device_telemetry", data)
		time.Sleep(5 * time.Second)
	}
}

func getRunningProcesses() []map[string]interface{} {
	var procs []map[string]interface{}
	out, err := exec.Command("tasklist", "/FO", "CSV", "/NH").Output()
	if err == nil {
		lines := strings.Split(string(out), "\n")
		count := 0
		hostname, _ := os.Hostname()
		for _, line := range lines {
			if line == "" { continue }
			parts := strings.Split(line, "\",\"")
			if len(parts) > 1 {
				procName := strings.Trim(parts[0], "\"")
				pid := strings.Trim(parts[1], "\"")
				
				if strings.ToLower(procName) == "tasklist.exe" || strings.ToLower(procName) == "conhost.exe" {
					continue
				}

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
					count++
				}
			}
		}
	}
	return procs
}

type Config struct {
	ManagerIP string `json:"manager_ip"`
}

func loadConfig(configPath string) Config {
	var cfg Config
	if data, err := os.ReadFile(configPath); err == nil {
		json.Unmarshal(data, &cfg)
	}
	return cfg
}

func saveConfig(configPath string, cfg Config) {
	if data, err := json.MarshalIndent(cfg, "", "  "); err == nil {
		os.WriteFile(configPath, data, 0644)
	}
}

func main() {
	managerIPFlag := flag.String("manager", "", "IP address of the XDR Manager")
	flag.Parse()

	execPath, err := os.Executable()
	var execDir string
	if err == nil {
		execDir = filepath.Dir(execPath)
	} else {
		execDir, _ = os.Getwd()
	}

	configPath := filepath.Join(execDir, "agent_config.json")
	savedCfg := loadConfig(configPath)

	managerIPStr = strings.TrimSpace(*managerIPFlag)

	if managerIPStr == "" {
		managerIPStr = strings.TrimSpace(os.Getenv("XDR_MANAGER_IP"))
	}
	if managerIPStr == "" {
		managerIPStr = strings.TrimSpace(os.Getenv("MANAGER_IP"))
	}
	if managerIPStr == "" && savedCfg.ManagerIP != "" {
		managerIPStr = savedCfg.ManagerIP
	}

	if managerIPStr == "" {
		fmt.Printf("Enter XDR Manager IP address (e.g. 192.168.1.50) [default 127.0.0.1]: ")
		var input string
		fmt.Scanln(&input)
		input = strings.TrimSpace(input)
		if input != "" {
			managerIPStr = input
		} else {
			managerIPStr = "127.0.0.1"
		}
		// Save chosen IP to agent_config.json for convenience next time
		savedCfg.ManagerIP = managerIPStr
		saveConfig(configPath, savedCfg)
	}

	ingestionURL = fmt.Sprintf("http://%s:8080/ingest", managerIPStr)

	fmt.Printf("Starting Genuine Telemetry XDR Agent (Reporting to Manager at %s)...\n", managerIPStr)

	// Start File Monitor
	cwd, _ := os.Getwd()
	targetDir := filepath.Join(execDir, "suspicious_files")
	repoTargetDir := filepath.Join(cwd, "..", "..", "suspicious_files")
	if info, err := os.Stat(filepath.Dir(repoTargetDir)); err == nil && info.IsDir() {
		targetDir = repoTargetDir
	}
	os.MkdirAll(targetDir, 0755)

	// Pre-fetch heavy WMI data asynchronously so telemetry is instantaneous and doesn't block startup
	go initHardwareCache()

	go processQueue()
	go monitorFiles(targetDir)
	go monitorNetwork()
	go monitorProcesses()
	go sendHeartbeat()
	go sendDeviceTelemetry()

	// Start Agent Command Listener (Layer 5 Orchestration)
	http.HandleFunc("/action/isolate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		log.Println("⚠️ [ORCHESTRATION] Received ISOLATE HOST command from XDR Backend!")
		log.Println("⚠️ [ORCHESTRATION] Actively terminating malicious processes (Remediation)...")

		// Active Threat Remediation (Kill Ransomware Processes)
		exec.Command("taskkill", "/F", "/IM", "wannacry.exe").Run()
		exec.Command("powershell", "-Command", "Get-Process -Name ransom_payload* -ErrorAction SilentlyContinue | Stop-Process -Force").Run()

		log.Println("⚠️ [ORCHESTRATION] Executing network isolation via Windows Firewall...")

		// REAL Host Isolation Commands
		// 1. Allow communication to the XDR backend (Manager IP)
		exec.Command("powershell", "-Command", fmt.Sprintf("New-NetFirewallRule -DisplayName 'XDR_ALLOW_BACKEND' -Direction Outbound -Action Allow -RemoteAddress %s -ErrorAction SilentlyContinue", managerIPStr)).Run()
		// 2. Block all other outbound traffic
		out, err := exec.Command("powershell", "-Command", "New-NetFirewallRule -DisplayName 'XDR_ISOLATE_HOST' -Direction Outbound -Action Block -RemoteAddress Any").CombinedOutput()

		if err != nil {
			log.Printf("⚠️ [ORCHESTRATION] Failed to apply firewall rule. Error: %v, Output: %s", err, string(out))
			log.Println("⚠️ [ORCHESTRATION] (Simulation Mode) Bypassing firewall block for demo purposes...")
		} else {
			log.Println("🔒 [ORCHESTRATION] Host is now ISOLATED from the network.")
		}

		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status": "success", "message": "Host successfully isolated (or simulated)"}`)
	})

	log.Println("Agent Command Listener started on :8082")
	if err := http.ListenAndServe(":8082", nil); err != nil {
		log.Fatalf("Agent listener failed: %v", err)
	}
}
