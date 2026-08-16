import urllib.request
import urllib.error
import json
import uuid
import socket
from datetime import datetime, timezone
import time

REAL_HOSTNAME = socket.gethostname()

def send_event(event_data):
    url = "http://localhost:8080/ingest"
    req = urllib.request.Request(url, method="POST")
    req.add_header("Content-Type", "application/json")
    
    data = json.dumps(event_data).encode("utf-8")
    
    try:
        response = urllib.request.urlopen(req, data=data)
        print(f"[+] Sent {event_data['event_type']} to Ingestion API (Response: {response.getcode()})")
    except urllib.error.URLError as e:
        print(f"[*] XDR not reachable. Operating in OFFLINE MODE.")
        print(f"[*] Saved {event_data['event_type']} event to 'offline_telemetry.log'")
        with open("offline_telemetry.log", "a") as f:
            f.write(json.dumps(event_data) + "\n")

def trigger_correlated_attack():
    print("========================================")
    print("  SIMULATING MULTI-STAGE APT (PHISHING) ")
    print("========================================")
    
    # STAGE 1: Email Gateway detects an email
    print("\n[Stage 1] Malicious Email Received...")
    email_event = {
        "event_id": str(uuid.uuid4()),
        "timestamp": datetime.now(timezone.utc).isoformat(),
        "event_type": "email_received",
        "schema_version": "1.0.0",
        "host": {"hostname": REAL_HOSTNAME, "os_type": "Windows"},
        "email": {
            "sender": "billing@fake-paypal-support.com",
            "subject": "URGENT: Your account has been charged $999",
            "attachment": "invoice_receipt.pdf.exe"
        }
    }
    send_event(email_event)
    time.sleep(2)

    # STAGE 2: Endpoint Agent detects file creation
    print("\n[Stage 2] User Downloads & Executes Attachment...")
    file_event = {
        "event_id": str(uuid.uuid4()),
        "timestamp": datetime.now(timezone.utc).isoformat(),
        "event_type": "file_creation",
        "schema_version": "1.0.0",
        "host": {"hostname": REAL_HOSTNAME, "os_type": "Windows"},
        "file": {
            "path": "C:\\Users\\Public\\Downloads\\invoice_receipt.pdf.exe",
            "hash_sha256": "5e884898da28047151d0e56f8dc6292773603d0d6aabbdd62a11ef721d1542d8",
            "size": 4096,
            "entropy": 5.1 # Normal entropy, bypasses static AI!
        }
    }
    send_event(file_event)
    time.sleep(2)

    # STAGE 3: Network Sensor detects C2 beacon
    print("\n[Stage 3] Malware Beacons to C2 Server...")
    net_event = {
        "event_id": str(uuid.uuid4()),
        "timestamp": datetime.now(timezone.utc).isoformat(),
        "event_type": "network_connect",
        "schema_version": "1.0.0",
        "host": {"hostname": REAL_HOSTNAME, "os_type": "Windows"},
        "connection": {
            "direction": "outbound",
            "protocol": "tcp",
            "src_ip": "192.168.1.100",
            "dest_ip": "185.130.5.231", # Known bad IP
            "dest_port": 443
        }
    }
    send_event(net_event)

    print("\n[!] Multi-Stage attack simulation completed!")
    print("[*] If XDR was running, the Correlation Engine should link these 3 events into a single Critical Incident.")
    print("[*] If XDR was offline, the events have been saved to 'offline_telemetry.log' for independent review.")

if __name__ == "__main__":
    trigger_correlated_attack()
