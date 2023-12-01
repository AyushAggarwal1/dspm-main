package dbdetection

import (
	"os"
	"os/exec"
	"strings"
)

func DetectRedisUsingProcessName() bool {
	return DetectRunningProcess("redis-server")
}

func DetectRedisService() bool {
	return DetectRunningService("redis.service")
}

func DetectRedisConfigPaths() bool {
	configFilePaths := []string{"/etc/redis/redis.conf", "/usr/local/etc/redis/redis.conf"}
	for _, path := range configFilePaths {
		if _, err := os.Stat(path); err == nil {
			return true
		}
	}
	return false
}

func DetectRedisUsingSystemctl() bool {
	cmd := exec.Command("systemctl", "status", "redis")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(output), "RUNNING")
}
