import os
import json
import time
import uuid
import socket
import urllib.request
import urllib.error
from datetime import datetime, timezone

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

REAL_HOSTNAME = socket.gethostname()

def send_event_to_manager(manager_ip, event_data):
    url = f"http://{manager_ip}:8080/ingest"
    req = urllib.request.Request(url, method="POST")
    req.add_header("Content-Type", "application/json")
    data = json.dumps(event_data).encode("utf-8")
    
    try:
        response = urllib.request.urlopen(req, data=data)
        print(f"[+] Successfully sent {event_data['event_type']} to Ingestion API at {manager_ip}:8080 (HTTP {response.getcode()})")
        return True
    except urllib.error.URLError as e:
        print(f"[-] Failed to reach Ingestion API at {url}: {e}")
        return False

def simulate_agent_ransomware_attack():
    print("\n--- [Demo 1] Simulating Real Endpoint Ransomware Velocity ---")
    print("[*] Creating rapid high-entropy locked files in 'suspicious_files/'...")
    
    target_dir = os.path.join(os.path.dirname(__file__), "suspicious_files")
    os.makedirs(target_dir, exist_ok=True)
    
    import random
    import string
    
    for i in range(1, 6):
        rand_str = ''.join(random.choices(string.ascii_lowercase + string.digits, k=6))
        filename = os.path.join(target_dir, f"ransom_payload_{i}_{rand_str}.locked")
        with open(filename, "wb") as f:
            f.write(os.urandom(1024 * 64)) # Random high-entropy bytes
        print(f"    -> Generated suspicious payload file: {filename}")
        time.sleep(0.1) # Fast velocity under 2 seconds
        
    print("\n[+] Done! The active xdr_agent.exe will detect mass file velocity & high-entropy, sending a Ransomware Threat Alert to the XDR Dashboard!")

def simulate_eicar_and_c2(manager_ip):
    print(f"\n--- [Demo 2] Sending EICAR Malware Hash & Cobalt Strike C2 Telemetry to {manager_ip} ---")
    
    # 1. EICAR Malware Hash
    eicar_event = {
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
    send_event_to_manager(manager_ip, eicar_event)
    time.sleep(1)

    # 2. C2 Beacon
    c2_event = {
        "event_id": str(uuid.uuid4()),
        "timestamp": datetime.now(timezone.utc).isoformat(),
        "event_type": "network_connect",
        "schema_version": "1.0.0",
        "host": {"hostname": REAL_HOSTNAME, "os_type": "Windows"},
        "connection": {
            "direction": "outbound",
            "protocol": "tcp",
            "src_ip": "192.168.1.50",
            "dest_ip": "185.130.5.231", # Known bad IP
            "dest_port": 443
        }
    }
    send_event_to_manager(manager_ip, c2_event)

def simulate_correlated_apt(manager_ip):
    print(f"\n--- [Demo 3] Simulating Correlated Multi-Stage Phishing APT to {manager_ip} ---")
    
    print("[Stage 1/3] Malicious Phishing Email received...")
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
    send_event_to_manager(manager_ip, email_event)
    time.sleep(1)

    print("[Stage 2/3] User Downloads & Executes Attachment...")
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
            "entropy": 5.1
        }
    }
    send_event_to_manager(manager_ip, file_event)
    time.sleep(1)

    print("[Stage 3/3] Malware Beacons to C2 Server...")
    c2_event = {
        "event_id": str(uuid.uuid4()),
        "timestamp": datetime.now(timezone.utc).isoformat(),
        "event_type": "network_connect",
        "schema_version": "1.0.0",
        "host": {"hostname": REAL_HOSTNAME, "os_type": "Windows"},
        "connection": {
            "direction": "outbound",
            "protocol": "tcp",
            "src_ip": "192.168.1.100",
            "dest_ip": "185.130.5.231",
            "dest_port": 443
        }
    }
    send_event_to_manager(manager_ip, c2_event)
    print("\n[!] Multi-Stage APT sequence sent! Check your XDR Dashboard for the Correlated Incident Alert!")

if __name__ == "__main__":
    manager_ip = get_manager_ip()
    print("===================================================")
    print("      XDR MULTI-VECTOR ATTACK SIMULATOR")
    print("===================================================")
    print(f"Current Machine Hostname : {REAL_HOSTNAME}")
    print(f"Default Manager IP       : {manager_ip}\n")
    
    try:
        user_ip = input(f"Enter XDR Manager IP address [Press Enter for {manager_ip}]: ").strip()
    except EOFError:
        user_ip = ""
        
    if user_ip:
        manager_ip = user_ip

    print("\nSelect Attack Simulation Type:")
    print("  [1] Real Endpoint Ransomware Velocity (Creates payload files detected by xdr_agent.exe)")
    print("  [2] EICAR Malware Drop & Cobalt Strike C2 Beacon")
    print("  [3] Multi-Stage Phishing APT (Correlated Incident)")
    print("  [4] Run ALL Demos (Full Suite)")
    
    try:
        choice = input("\nEnter choice [1-4, default 4]: ").strip()
    except EOFError:
        choice = "4"
    
    if choice == "1":
        simulate_agent_ransomware_attack()
    elif choice == "2":
        simulate_eicar_and_c2(manager_ip)
    elif choice == "3":
        simulate_correlated_apt(manager_ip)
    else:
        simulate_agent_ransomware_attack()
        simulate_eicar_and_c2(manager_ip)
        simulate_correlated_apt(manager_ip)
        
    print("\n[★] Attack simulation complete! Check your XDR Dashboard for real-time Threat Alerts.")
