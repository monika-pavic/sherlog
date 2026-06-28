package helpers

import (
	"bytes"
)


func BytesToString(raw []byte) string {
	if idx := bytes.IndexByte(raw, 0); idx >= 0 {
		return string(raw[:idx])
	}
	return string(raw)
}
