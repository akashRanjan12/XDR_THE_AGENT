use std::time::Duration;
use serde::{Deserialize, Serialize};
use uuid::Uuid;
use reqwest::blocking::Client;
use std::collections::HashMap;

#[derive(Serialize, Deserialize, Clone)]
struct TelemetrySession {
    created_at: String,
    expires_at: String,
    user: String,
    ip: String,
    isp: String,
    location: Location,
}

#[derive(Serialize, Deserialize, Clone)]
struct Location {
    city: String,
    country: String,
}

#[derive(Serialize, Deserialize, Clone)]
struct DeviceFingerprint {
    fingerprint: String,
    os: String,
    screen: String,
    cpu_cores: u32,
    memory_gb: u64,
    platform: String,
    language: String,
    fonts: Vec<String>,
    color_depth: String,
    timezone: String,
    user_agent: String,
    canvas_hash: String,
    audio_hash: String,
    webgl_hash: String,
    proxy_vpn: String,
}

#[derive(Serialize, Deserialize, Clone)]
struct AppInfo {
    name: String,
    path: String,
}

#[derive(Serialize, Deserialize, Clone)]
struct ProcessInfo {
    pid: u32,
    name: String,
    cpu: String,
    memory_mb: u32,
}

#[derive(Serialize, Deserialize, Clone)]
struct DeviceTelemetry {
    event_type: String,
    agent_id: String,
    collection_timestamp: String,
    session: TelemetrySession,
    device: DeviceFingerprint,
    foreground_app: AppInfo,
    running_processes: Vec<ProcessInfo>,
}

fn get_system_fingerprint() -> DeviceFingerprint {
    // Simulated/Stubbed for now.
    DeviceFingerprint {
        fingerprint: "23d729d58a038b5f".to_string(),
        os: "Windows 10 Pro".to_string(),
        screen: "1920x1080".to_string(),
        cpu_cores: 8,
        memory_gb: 16,
        platform: "Win32".to_string(),
        language: "en-US".to_string(),
        fonts: vec!["Arial".to_string()],
        color_depth: "32-bit".to_string(),
        timezone: "UTC".to_string(),
        user_agent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/115.0.0.0 Safari/537.36".to_string(),
        canvas_hash: "6c8e3e253572aaee6".to_string(),
        audio_hash: "101b7302225a72e4".to_string(),
        webgl_hash: "41576c3a1839d914".to_string(),
        proxy_vpn: "None".to_string(),
    }
}

fn get_public_ip() -> String {
    let client = Client::new();
    if let Ok(res) = client.get("https://api.ipify.org").send() {
        if let Ok(ip) = res.text() {
            return ip;
        }
    }
    "127.0.0.1".to_string()
}

fn main() {
    println!("XDR Rust Agent Starting...");
    let agent_id = Uuid::new_v4().to_string();
    let manager_ip = std::env::args().nth(2).unwrap_or("127.0.0.1".to_string());
    let ingestion_url = format!("http://{}:8080/ingest", manager_ip);
    
    let created_at = chrono::Utc::now();
    let expires_at = created_at + chrono::Duration::hours(24);

    let client = Client::new();

    loop {
        let ip = get_public_ip();
        let telemetry = DeviceTelemetry {
            event_type: "device_telemetry".to_string(),
            agent_id: agent_id.clone(),
            collection_timestamp: chrono::Utc::now().to_rfc3339(),
            session: TelemetrySession {
                created_at: created_at.to_rfc3339(),
                expires_at: expires_at.to_rfc3339(),
                user: "DOMAIN\\User".to_string(),
                ip,
                isp: "Unknown".to_string(), // Backend enriches
                location: Location {
                    city: "Unknown".to_string(), // Backend enriches
                    country: "Unknown".to_string(),
                }
            },
            device: get_system_fingerprint(),
            foreground_app: AppInfo {
                name: "explorer.exe".to_string(),
                path: "C:\\Windows\\explorer.exe".to_string(),
            },
            running_processes: vec![],
        };

        if let Ok(json) = serde_json::to_string(&telemetry) {
            let _ = client.post(&ingestion_url)
                .header("Content-Type", "application/json")
                .body(json)
                .send();
        }

        std::thread::sleep(Duration::from_secs(10));
    }
}
