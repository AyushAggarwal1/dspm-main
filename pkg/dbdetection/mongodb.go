package dbdetection

import (
	"os"
	"os/exec"
	"strings"
)

func DetectMongoDBUsingProcessName() bool {
	return DetectRunningProcess("mongod")
}

func DetectMongoDBService() bool {
	return DetectRunningService("mongod.service")
}

func DetectMongoDBConfigPaths() bool {
	configFilePaths := []string{"/etc/mongod.conf", "/etc/mongodb/mongod.conf", "/usr/local/etc/mongod.conf"}
	for _, path := range configFilePaths {
		if _, err := os.Stat(path); err == nil {
			return true
		}
	}
	return false
}

func DetectMongoDBUsingSystemctl() bool {
	cmd := exec.Command("systemctl", "status", "mongod")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(output), "RUNNING")
}
