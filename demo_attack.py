import os
import urllib.request
import urllib.error
import json
import uuid
import socket
from datetime import datetime, timezone
import time

def get_manager_ip():
    ip = os.getenv("XDR_MANAGER_IP") or os.getenv("MANAGER_IP")
    if ip:
        return ip.strip()

    config_paths = [
        os.path.join(os.path.dirname(__file__), "agent", "win-ring3-agent", "agent_config.json"),
        os.path.join(os.path.dirname(__file__), "agent_config.json"),
    ]
    for path in config_paths:
        if os.path.exists(path):
            try:
                with open(path, "r") as f:
                    cfg = json.load(f)
                    if cfg.get("manager_ip"):
                        return cfg["manager_ip"].strip()
            except Exception:
                pass
    return "127.0.0.1"

MANAGER_IP = get_manager_ip()
REAL_HOSTNAME = socket.gethostname()

def send_event(event_data, max_retries=3):
    url = f"http://{MANAGER_IP}:8080/ingest"
    req = urllib.request.Request(url, method="POST")
    req.add_header("Content-Type", "application/json")
    
    data = json.dumps(event_data).encode("utf-8")
    
    for attempt in range(max_retries):
        try:
            response = urllib.request.urlopen(req, data=data)
            print(f"[+] Successfully sent {event_data['event_type']} to Ingestion API at {url}. Response: {response.getcode()}")
            return
        except urllib.error.URLError as e:
            if hasattr(e, 'code') and e.code == 500:
                print(f"[-] Ingestion API returned 500. Retrying ({attempt+1}/{max_retries})")
                time.sleep(2)
            else:
                print(f"[-] Failed to connect to Ingestion API at {url}")
                print("    Ensure that the XDR backend services are running on the Manager machine.")
                print(f"    Error details: {e}")
                return

def simulate_ransomware_execution():
    print("\n--- Simulating Real Malware Drop (EICAR Hash) ---")
    event = {
        "event_id": str(uuid.uuid4()),
        "timestamp": datetime.now(timezone.utc).isoformat(),
        "event_type": "file_creation",
        "schema_version": "1.0.0",
        "host": {"hostname": REAL_HOSTNAME, "os_type": "Windows"},
        "file": {
            "path": "C:\\Windows\\Temp\\eicar-test.exe",
            "hash_sha256": "275a021bbfb6489e54d471899f7db9d1663fc695ec2fe2a2c4538aabf651fd0f",
            "size": 68,
            "entropy": 0.00
        }
    }
    send_event(event)

def simulate_c2_beacon():
    print("\n--- Simulating Malicious IP Connection (WannaCry C2) ---")
    event = {
        "event_id": str(uuid.uuid4()),
        "timestamp": datetime.now(timezone.utc).isoformat(),
        "event_type": "network_connect",
        "schema_version": "1.0.0",
        "host": {"hostname": REAL_HOSTNAME, "os_type": "Windows"},
        "connection": {
            "direction": "outbound",
            "protocol": "tcp",
            "src_ip": "192.168.1.50",
            "dest_ip": "185.130.5.231", # Known highly malicious Cobalt Strike C2 IP
            "dest_port": 443
        }
    }
    send_event(event)

if __name__ == "__main__":
    print("========================================")
    print("       XDR LIVE ATTACK SIMULATOR")
    print("========================================")
    
    simulate_ransomware_execution()
    time.sleep(1)
    simulate_c2_beacon()
    
    print("\n[!] Attack payloads delivered.")
    print("[*] Check your backend terminal window to see the XDR react in real-time!")
