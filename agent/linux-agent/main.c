#include <linux/bpf.h>
#include <linux/ptrace.h>
#include <bpf/bpf_helpers.h>

// Phase 4: XDR Linux eBPF Agent - Process Execution Hook
// This attaches to sys_enter_execve to capture process creation on Linux

SEC("tracepoint/syscalls/sys_enter_execve")
int bpf_prog(struct trace_event_raw_sys_enter* ctx) {
    char filename[256];
    
    // Read the filename being executed
    bpf_probe_read_user_str(filename, sizeof(filename), (const char*)ctx->args[0]);
    
    // In a real agent, this event is pushed to a BPF ring buffer
    // User-space reads the buffer, formats it to our XDR Schema, and sends to Ingestion API
    bpf_printk("XDR Agent: Executed %s\n", filename);
    
    return 0;
}

char _license[] SEC("license") = "GPL";
