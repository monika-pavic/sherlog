package helpers

import (
	"bufio"
	"os"
	"sort"
	"strconv"
	"strings"
)

type KernelSymbol struct {
	Addr   uint64
	Name   string
	Module string
}

type KernelSymbols struct {
	symbols []KernelSymbol
}

func LoadKernelSymbols() (*KernelSymbols, error) {
	f, err := os.Open("/proc/kallsyms")
	if err != nil {
		return nil, err
	}
	defer f.Close()

	symbols := make([]KernelSymbol, 0, 100000)

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())

		// Format:
		// address type symbol [module]
		if len(fields) < 3 {
			continue
		}

		addr, err := strconv.ParseUint(fields[0], 16, 64)
		if err != nil {
			continue
		}

		module := "<kernel>"

		if len(fields) >= 4 {
			m := fields[3]

			if strings.HasPrefix(m, "[") &&
				strings.HasSuffix(m, "]") {
				module = strings.Trim(m, "[]")
			}
		}

		symbols = append(symbols, KernelSymbol{
			Addr:   addr,
			Name:   fields[2],
			Module: module,
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	sort.Slice(symbols, func(i, j int) bool {
		return symbols[i].Addr < symbols[j].Addr
	})

	return &KernelSymbols{
		symbols: symbols,
	}, nil
}


func (ks *KernelSymbols) ResolveKernelModule(addr uint64) string {
	if len(ks.symbols) == 0 {
		return "<unknown>"
	}

	idx := sort.Search(
		len(ks.symbols),
		func(i int) bool {
			return ks.symbols[i].Addr > addr
		},
	)

	if idx == 0 {
		return "<kernel>"
	}

	symbol := ks.symbols[idx-1]

	return symbol.Module
}