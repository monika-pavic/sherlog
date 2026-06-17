//go:build ignore

#include "vmlinux.h"
#include <bpf/bpf_helpers.h>
#include <bpf/bpf_tracing.h>
#include <bpf/bpf_core_read.h>

// Maximale Länge für Modulnamen, inklusive Nullterminator.
#define NAME_LEN 64

// Struktur, die Informationen zu einer registrierten notifier_block enthält.
// Diese Struktur wird in die eBPF-Map `notifiers` geschrieben.
struct notifier_info {
    __u64 ts_ns;        // Zeitstempel (Nanosekunden) der Registrierung
    __u32 pid;          // PID des Prozesses, der das Modul geladen hat
    char  modname[NAME_LEN]; // Name des Moduls (falls verfügbar)
};


struct {
    __uint(type, BPF_MAP_TYPE_RINGBUF);
    __type(value, struct notifier_info);
    __uint(max_entries, 4096);
} notifiers SEC(".maps");


struct {
    __uint(type, BPF_MAP_TYPE_HASH);
    __type(key, __u32);
    __type(value, char[
        
    ]);
    __uint(max_entries, 4096);
} loading SEC(".maps");

// check init module temporary for module name
// SEC("kprobe/do_init_module")
// int BPF_KPROBE(do_init_module, struct module *mod)
// {
//     __u32 pid = bpf_get_current_pid_tgid() >> 32;
//     char name[NAME_LEN] = {};

//     // Offset 24: enum module_state(4) + padding(4) + list_head(16) = 24
//     bpf_probe_read_kernel_str(name, sizeof(name), (char *)mod + 24);

//     bpf_printk("[do_init_module] pid=%d module=%s\n", pid, name);
//     bpf_map_update_elem(&loading, &pid, name, BPF_ANY);
//     return 0;
// }


SEC("kprobe/register_keyboard_notifier")
int BPF_KPROBE(register_keyboard_notifier, struct notifier_block *nb)
{
    // Aktuelle PID (oben 32 Bit)
    __u32 pid = bpf_get_current_pid_tgid() >> 32;

    struct notifier_info *module_info;

    module_info = bpf_ringbuf_reserve(&notifiers, sizeof(struct notifier_info), 0);
    if (!module_info) {
        return 0;
    }

    char *modname = bpf_map_lookup_elem(&loading, &pid);
    if (modname) {
        __builtin_memcpy(module_info->modname, modname, NAME_LEN);
        // Einmal benutzt, Eintrag wieder entfernen
        bpf_map_delete_elem(&loading, &pid);
    }
    else {
        module_info->modname[0] = '\0'; // Kein Modulname verfügbar
    }

    module_info->ts_ns = bpf_ktime_get_ns(); // Zeitpunkt der Registrierung
    module_info->pid = pid;
    bpf_ringbuf_submit(module_info, 0);

    return 0;
}


// Lizenz-String: erlaubt Laden in den Kernel (Dual MIT/GPL)
char __license[] SEC("license") = "Dual MIT/GPL";
