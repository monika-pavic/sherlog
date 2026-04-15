package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func mapCodes(path string) map[int]string {
	dat, _ := os.ReadFile(path)

	return parseKeyCodes(strings.Split(string(dat), "\n"))
}

func parseKeyCodes(lines []string) map[int]string {
	result := make(map[int]string)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || !strings.Contains(line, "KEY_") || !strings.HasPrefix(line, "#define") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 3 {
			continue
		}
		name := parts[1]
		if len(name) > 3 {
			name = name[4:]
		} else {
			fmt.Print("-----------")
			fmt.Println(name)
		}
		codeStr := parts[2]

		if i := strings.IndexAny(codeStr, "/*"); i != -1 {
			codeStr = codeStr[:i]
		}
		codeStr = strings.TrimSpace(codeStr)

		code, err := strconv.ParseInt(codeStr, 0, 0)
		if err != nil {
			codeStr = strings.TrimRightFunc(codeStr, func(r rune) bool {
				return r < '0' || r > '9'
			})
			if codeStr == "" {
				continue
			}
			c2, err2 := strconv.Atoi(codeStr)
			if err2 != nil {
				continue
			}
			result[c2] = name
			fmt.Print(c2)
			fmt.Print("->")
			fmt.Println(name)
			continue
		}
		result[int(code)] = name
	}
	return result
}
