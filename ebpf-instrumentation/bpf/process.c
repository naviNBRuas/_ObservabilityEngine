#include <linux/bpf.h>
#include "headers/common.h"
#include "headers/bpf_helpers.h"

// Define the event struct that will be sent to userspace
typedef struct process_event_t {
    __u64 timestamp;
    __u32 pid;
    __u32 ppid;
    __u32 uid;
    __u32 gid;
    char comm[16];
    char filename[256];
} process_event_t;

// Define the PerfEventArray map
struct {
    __uint(type, BPF_MAP_TYPE_PERF_EVENT_ARRAY);
    __uint(key_size, sizeof(__u32));
    __uint(value_size, sizeof(__u32));
} events SEC(".maps");

// x86_64 specific pt_regs layout
struct sys_pt_regs {
	unsigned long r15;
	unsigned long r14;
	unsigned long r13;
	unsigned long r12;
	unsigned long bp;
	unsigned long bx;
	unsigned long r11;
	unsigned long r10;
	unsigned long r9;
	unsigned long r8;
	unsigned long ax;
	unsigned long cx;
	unsigned long dx;
	unsigned long si;
	unsigned long di;
	unsigned long orig_ax;
	unsigned long ip;
	unsigned long cs;
	unsigned long flags;
	unsigned long sp;
	unsigned long ss;
};

#define PT_REGS_PARM1(x) ((x)->di)

SEC("kprobe/sys_execve")
int kprobe_execve(struct sys_pt_regs *ctx) {
    process_event_t event = {};
    
    // Get timestamp
    event.timestamp = bpf_ktime_get_ns();
    
    // Get PID and TGID
    __u64 id = bpf_get_current_pid_tgid();
    event.pid = id >> 32;
    
    // Get UID/GID
    __u64 uid_gid = bpf_get_current_uid_gid();
    event.uid = uid_gid & 0xFFFFFFFF;
    event.gid = uid_gid >> 32;
    
    // Get command name
    bpf_get_current_comm(&event.comm, sizeof(event.comm));
    
    // Get filename (first argument)
    // On x86_64, arg1 is in di.
    char *filename_ptr = (char *)PT_REGS_PARM1(ctx);
    bpf_probe_read_str(&event.filename, sizeof(event.filename), filename_ptr);
    
    // Submit event
    bpf_perf_event_output(ctx, &events, BPF_F_CURRENT_CPU, &event, sizeof(event));
    
    return 0;
}

char _license[] SEC("license") = "GPL";