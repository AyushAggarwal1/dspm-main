package dbdetection

import (
	"os"
	"os/exec"
	"strings"
	log "github.com/sirupsen/logrus"
)

func DetectMysqlUsingProcessName() bool {
	return DetectRunningProcess("mysqld")
}

func DetectMysqlService() bool {
	return DetectRunningService("mysql.service")
}

func DetectMySqlConfigPaths() bool {
	configFilePaths := []string{"/etc/my.cnf", "/etc/mysql/my.cnf", "/usr/local/mysql/my.cnf"}
	for _, path := range configFilePaths {
		if _, err := os.Stat(path); err == nil {
			return true
		}
	}
	return false
}

func DetectMysqlUsingSystemctl() bool {
	cmd := exec.Command("systemctl", "status", "mysql")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(output), "RUNNING")
}

func DetectBinaryInLookupDirs(binaryName string,lookupDirectories[]string)bool{
	for _,dir := range lookupDirectories{
		files,err := os.ReadDir(dir)
		if err != nil{
			log.Error(err)
		}else{
			for _,file := range files{
				if file.Name() == binaryName{
					return true
				}
			}
		}
	}
	return false
}

func DetectMySql() bool {
	return (DetectMysqlUsingProcessName() || DetectMysqlService() || DetectMySqlConfigPaths() || DetectMysqlUsingSystemctl())
}
