use serde_json::json;
use reqwest::Client;
use std::time::Duration;
use uuid::Uuid;
use chrono::Utc;

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    println!("Starting XDR Win Ring-3 Agent (User-Mode)");
    println!("Listening to ETW Microsoft-Windows-Kernel-Process / Network...");

    let client = Client::new();
    let ingestion_url = "http://localhost:8080/ingest";

    loop {
        tokio::time::sleep(Duration::from_secs(10)).await;

        let event_id = Uuid::new_v4().to_string();
        let timestamp = Utc::now().to_rfc3339();

        let mock_event = json!({
            "event_id": event_id,
            "timestamp": timestamp,
            "event_type": "network_connect",
            "schema_version": "1.0.0",
            "host": {
                "hostname": "DESKTOP-JOHN",
                "os_type": "Windows",
                "os_version": "10.0.19045",
                "agent_id": "agent-win-001"
            },
            "user": {
                "uid": "S-1-5-21-123456789",
                "name": "jdoe"
            },
            "connection": {
                "direction": "outbound",
                "protocol": "tcp",
                "src_ip": "192.168.1.100",
                "src_port": 52345,
                "dest_ip": "203.0.113.45",
                "dest_port": 443,
                "dest_domain": "malicious-c2-server.com"
            },
            "raw": "{\"ProviderName\":\"Microsoft-Windows-Kernel-Network\",\"EventData\":\"Mocked C2 Beacon\"}"
        });

        println!("Generated Network Connect Event (C2 Beacon) - Sending to {}", ingestion_url);
        
        match client.post(ingestion_url).json(&mock_event).send().await {
            Ok(res) => println!("Ingestion API Response: {}", res.status()),
            Err(e) => println!("Failed to send event: {}", e),
        }
    }
}
