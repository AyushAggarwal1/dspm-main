package dbdetection

import (
	"os"
	"os/exec"
	"path"
	"strings"
)

func DetectPostgresUsingProcessName() bool {
	return DetectRunningProcess("postgres")
}

func DetectPostgresqlService()bool{
	return DetectRunningService("postgresql.service")
}

func DetectPostgresqlConfigPaths() bool {
	configFilePaths := []string{"/etc/postgresql", "/usr/local/pgsql"}
	for _, path := range configFilePaths {
		if _, err := os.Stat(path); err == nil {
			return true
		}
	}
	return false
}

func DetectPostgresqlConfigs(rootPath string)bool{
	configFilePaths := []string{path.Join(rootPath,"/etc/postgresql"), path.Join(rootPath,"/usr/local/pgsql")}
	for _, path := range configFilePaths {
		if _, err := os.Stat(path); err == nil {
			return true
		}
	}
	return false
}
func DetectPostgreSqlUsingSystemctl() bool {
	cmd := exec.Command("systemctl", "status", "postgresql")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(output), "RUNNING")
}

func DetectPostgreSql()bool{
	return (DetectPostgreSqlUsingSystemctl() || DetectPostgresUsingProcessName()|| DetectPostgresqlConfigPaths()||DetectPostgresqlService())
}