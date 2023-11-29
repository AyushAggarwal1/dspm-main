package dbdetection

import (
	"github.com/shirou/gopsutil/v3/process"
	log "github.com/sirupsen/logrus"
)

func DetectProcess(processName string) bool {
	processes, err := process.Processes()
	if err != nil {
		log.Error("DetectPostgresUsingProcessName: " + err.Error())
	} else {
		for _, process := range processes {
			name, _ := process.Name()
			if name == processName {
				return true
			}
		}
	}
	return false
}
