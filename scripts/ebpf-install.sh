#!/usr/bin/env bash

set -e

# Check if the script is run as root
if [ "$EUID" -ne 0 ]; then
  echo "Please run with sudo"
  exit 1
fi

echo "Installing eBPF dependencies..."
sudo apt update
sudo apt install -y clang libbpf-dev linux-headers-$(uname -r) llvm linux-tools-$(uname -r)


echo "Linking libbpf headers..."
ln -sf /usr/include/asm-generic/ /usr/include/asm


echo "Dumping vmlinux.h headers..."
bpftool btf dump file /sys/kernel/btf/vmlinux format c > internal/kernel/ebpf/vmlinux.h
