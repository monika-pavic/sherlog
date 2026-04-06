package detector

import (
	"fmt"
	"os/exec"
	"strings"

	"kds/model"
)

type NetworkDetector struct {
	NetPattern string
}

func newNetworkDetector(NetPattern string) *NetworkDetector {
	return &NetworkDetector{NetPattern: netPattern}
}

func (n *NetworkDetector) Name() string {
	return "NetworkDetector"
}

func (n *Networkdetector) Detect() ([]model.Result, error) {} // muss mich in ss ein bisschen reinlesen, to be continued