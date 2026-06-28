package helpers

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"bytes"
)


func BytesToString(raw []byte) string {
	if idx := bytes.IndexByte(raw, 0); idx >= 0 {
		return string(raw[:idx])
	}
	return string(raw)
}


// Resolves the kernel module name from the given instruction pointer (IP) address.
// The Instruction Pointer (IP) is the address of the function that triggered the event in the kernel.
func ResolveKernelModule(ip uint64) string {

	f, err := os.Open("/proc/kallsyms")
	if err != nil {
		return "<unknown>"
	}
	defer f.Close()

	var (
		bestAddr uint64
		bestMod  string
	)

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {

		line := scanner.Text()

		// Example line from /proc/kallsyms:
		//
		// ffffffffc08e35d0 t hidinput_connect [usbhid]
		//
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}

		module := fields[3]

		if len(module) < 2 ||
			module[0] != '[' ||
			module[len(module)-1] != ']' {
			continue
		}

		addr, err := strconv.ParseUint(fields[0], 16, 64)
		if err != nil {
			continue
		}

		if addr <= ip && addr >= bestAddr {
			bestAddr = addr
			bestMod = module[1 : len(module)-1]
		}
	}

	if bestMod == "" {
		return "<kernel>"
	}

	return bestMod
}