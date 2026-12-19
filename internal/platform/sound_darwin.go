package platform

import (
	"os/exec"
	"strconv"
)

func PlaySound(path string, volume, maxVolume int) error {
	gain := 1.0
	if volume > 0 && volume < maxVolume {
		gain = float64(volume) / float64(maxVolume)
	}
	cmd := exec.Command("/usr/bin/afplay", "-v", strconv.FormatFloat(gain, 'f', 3, 64), path)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
