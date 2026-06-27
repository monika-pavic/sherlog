//go:build ignore

#include "vmlinux.h"
#include <bpf/bpf_helpers.h>
#include <bpf/bpf_tracing.h>
#include <bpf/bpf_core_read.h>

// Max module name length including the trailing zero byte.
#define NAME_LEN 64

struct event {
    __u64 ts_ns;
    __u32 pid;
    char modname[NAME_LEN];
};

struct {
    __uint(type, BPF_MAP_TYPE_RINGBUF);
    __uint(max_entries, 4096);
} notifiers SEC(".maps");

struct {
    __uint(type, BPF_MAP_TYPE_HASH);
    __uint(max_entries, 1024);
    __type(key, __u32);
    __type(value, char[NAME_LEN]);
} loading SEC(".maps");

SEC("kprobe/do_init_module")
int BPF_KPROBE(do_init_module, struct module *mod)
{
    __u32 pid = bpf_get_current_pid_tgid() >> 32;
    __u32 key = 0;
    char modname[NAME_LEN] = {};

    BPF_CORE_READ_STR_INTO(modname, mod, name);
    bpf_printk("do_init_module pid=%u name=%s", pid, modname);
    bpf_map_update_elem(&loading, &key, modname, BPF_ANY);

    return 0;
}

SEC("kprobe/register_keyboard_notifier")
int BPF_KPROBE(register_keyboard_notifier, struct notifier_block *nb)
{
    __u32 pid = bpf_get_current_pid_tgid() >> 32;
    __u32 key = 0;
    struct event *event;
    char *modname;

    event = bpf_ringbuf_reserve(&notifiers, sizeof(*event), 0);
    if (!event)
        return 0;

    event->ts_ns = bpf_ktime_get_ns();
    event->pid = pid;
    __builtin_memset(event->modname, 0, sizeof(event->modname));

    modname = bpf_map_lookup_elem(&loading, &key);
    if (modname) {
        __builtin_memcpy(event->modname, modname, NAME_LEN);
        bpf_map_delete_elem(&loading, &key);
    }

    bpf_ringbuf_submit(event, 0);
    return 0;
}

// License string required for kernel loading.
char __license[] SEC("license") = "Dual MIT/GPL";
