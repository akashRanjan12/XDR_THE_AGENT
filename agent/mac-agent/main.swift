import EndpointSecurity
import Foundation

// Phase 4: XDR macOS ESF Agent
// Uses Endpoint Security Framework to capture events

class XDRAgent {
    var client: OpaquePointer?

    func start() {
        print("Starting XDR macOS Agent via EndpointSecurity...")
        
        let res = es_new_client(&client) { client, message in
            let eventType = message.pointee.event_type
            
            if eventType == ES_EVENT_TYPE_NOTIFY_EXEC {
                let process = message.pointee.event.exec.target
                let executable = process.pointee.executable.pointee.path
                
                // Convert to XDR Schema and send to Ingestion API
                print("XDR Agent (macOS): Process Executed - \(executable)")
            }
        }
        
        guard res == ES_NEW_CLIENT_RESULT_SUCCESS else {
            print("Failed to initialize ES client. Are you running as root with Full Disk Access?")
            return
        }

        let events: [es_event_type_t] = [ES_EVENT_TYPE_NOTIFY_EXEC]
        es_subscribe(client!, events, 1)
        print("Subscribed to EXEC events.")
    }
}

let agent = XDRAgent()
agent.start()
dispatchMain()
