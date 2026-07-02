//go:build ignore

#include "vmlinux.h"

#include <bpf/bpf_helpers.h>
#include <bpf/bpf_tracing.h>
#include <bpf/bpf_core_read.h>

#define AF_UNIX 1

// https://stackoverflow.com/questions/34829600/why-is-the-maximal-path-length-allowed-for-unix-sockets-on-linux-108
#define UNIX_PATH_LEN 108
#define X11_PATH_LEN  64


struct x11_event {
    __u32 pid;
    char socket[UNIX_PATH_LEN];
};

// 256 KB ring buffer to send events to user space
struct {
    __uint(type, BPF_MAP_TYPE_RINGBUF);
    __uint(max_entries, 256 * 1024);
} x11_notifiers SEC(".maps");


// Deduplication map to avoid sending the same PID multiple times
struct {
    __uint(type, BPF_MAP_TYPE_LRU_HASH);
    __uint(max_entries, 16384);

    __type(key, __u32);
    __type(value, __u8);
} seen_pids SEC(".maps");



// Check for /tmp/.X11-unix/ in the path. This only detect the most common case, but is enough for our purpose.
__always_inline bool is_x11_socket(const char *path){
#pragma unroll
    for (int i = 0; i < X11_PATH_LEN - 10; i++) {

        if (path[i] == '\0')
            return false;


        if (path[i]     == '/' &&
            path[i + 1] == '.' &&
            path[i + 2] == 'X' &&
            path[i + 3] == '1' &&
            path[i + 4] == '1' &&
            path[i + 5] == '-' &&
            path[i + 6] == 'u' &&
            path[i + 7] == 'n' &&
            path[i + 8] == 'i' &&
            path[i + 9] == 'x' &&
            path[i +10] == '/')
        {
            return true;
        }
    }

    return false;
}



SEC("tracepoint/syscalls/sys_enter_connect")
int x11_socket_listener(struct trace_event_raw_sys_enter *ctx) {

    struct sockaddr_un *addr; // Pointer to UNIX socket address structure
    struct x11_event *event; // Pointer to ring buffer element
    char path[UNIX_PATH_LEN]; // Buffer to hold the socket path
    __u16 family = 0; // Variable to hold the address family


    // Read the arguments from the tracepoint context connect syscall
    addr = (struct sockaddr_un *)ctx->args[1]; 
    int addrlen = ctx->args[2];

    if (!addr)
        return 0;

    if (addrlen < sizeof(__u16))
        return 0;

    // Read the address family from user space
    if (bpf_probe_read_user(
            &family,
            sizeof(family),
            &addr->sun_family))
        return 0;

    if (family != AF_UNIX)
        return 0;



    // Read the socket path from user space
    if (bpf_probe_read_user_str(
            path,
            sizeof(path),
            addr->sun_path) <= 0)
        return 0;

    if (!is_x11_socket(path))
        return 0;


    // Deduplicate events by PID
    __u32 pid = bpf_get_current_pid_tgid() >> 32;
    __u8 *exists;

    exists = bpf_map_lookup_elem(
        &seen_pids,
        &pid
    );

    if (exists)
        return 0;

    __u8 value = 1;

    bpf_map_update_elem(
        &seen_pids,
        &pid,
        &value,
        BPF_ANY
    );

    // Reserve space in the ring buffer for the event
    event = bpf_ringbuf_reserve(
        &x11_notifiers,
        sizeof(*event),
        0
    );
    if (!event)
        return 0;


    // Fill the event structure with the PID and socket path
    event->pid = pid;

    __builtin_memcpy(
        event->socket,
        path,
        sizeof(event->socket)
    );


    bpf_ringbuf_submit(event, 0);
    return 0;
}



char __license[] SEC("license") = "Dual MIT/GPL";