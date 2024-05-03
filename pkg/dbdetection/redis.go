package dbdetection

import "os"

func DetectRedis() bool {
	return DetectRedisUsingServiceName() || DetectRedisUsingConfigFile()
}

func DetectRedisUsingServiceName() bool {
	return DetectRunningService("redis.service")
}

func DetectRedisUsingConfigFile() bool {
	configPath := "/etc/redis/redis.conf"
	_,err := os.Stat(configPath)
	return err == nil
}
