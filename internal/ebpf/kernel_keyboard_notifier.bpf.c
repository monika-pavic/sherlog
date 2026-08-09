//go:build ignore

#include "vmlinux.h"

#include <bpf/bpf_helpers.h>
#include <bpf/bpf_tracing.h>
#include <bpf/bpf_core_read.h>

#define TASK_COMM_LEN 16

struct notifier_event {
    __u64 ts_ns;
    __u32 pid;
    __u64 callback_addr; // Address of notifier_block->notifier_call to identify the kernel module
    char comm[TASK_COMM_LEN];
};

struct {
    __uint(type, BPF_MAP_TYPE_RINGBUF);
    __uint(max_entries, 256 * 1024);
} keyboard_notifiers SEC(".maps");


SEC("kprobe/register_keyboard_notifier")
int BPF_KPROBE(register_keyboard_notifier)
{
    struct notifier_event *event;
    struct notifier_block *nb;
    void *callback;

    event = bpf_ringbuf_reserve(
        &keyboard_notifiers,
        sizeof(*event),
        0
    );

    if (!event)
        return 0;

    event->ts_ns = bpf_ktime_get_ns();
    event->pid   = bpf_get_current_pid_tgid() >> 32;

    bpf_get_current_comm(
        event->comm,
        sizeof(event->comm)
    );

    nb = (struct notifier_block *)PT_REGS_PARM1(ctx);
    event->callback_addr = (__u64)BPF_CORE_READ(nb, notifier_call);

    bpf_ringbuf_submit(event, 0);

    return 0;
}

char __license[] SEC("license") = "Dual MIT/GPL";