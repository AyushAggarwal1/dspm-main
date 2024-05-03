package dbdetection

import (
	"os"

	"github.com/shirou/gopsutil/v3/process"
	log "github.com/sirupsen/logrus"
)

func DetectRunningProcess(processName string) bool {
	processes, err := process.Processes()
	if err != nil {
		log.Error("DetectProcess: " + err.Error())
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

func DetectRunningService(serviceName string)bool{
	lookupPaths := []string{"/usr/lib/systemd/system/","/lib/systemd/system/"}
	for _,path := range lookupPaths{
		serviceFilePath := path+serviceName
		if _,err := os.Stat(serviceFilePath);err==nil{
			return true
		}else{
			continue
		}
	}
	return false
}

func DetectAllExistingDatabases()[]string{
	var dbs []string
	mysqlStatus := DetectMySql()
	postgreSqlStatus := DetectPostgreSql()
	mongodbStatus := DetectMongo()
	// oracleStatus := DetectOracleInstallation()
	// redisStatus := DetectRedis()

	if mysqlStatus{
		dbs = append(dbs,"mysql")
	}
	if postgreSqlStatus{
		dbs = append(dbs,"postgresql")
	}
	if mongodbStatus{
		dbs = append(dbs,"mongodb")
	}
	// if oracleStatus{
	// 	dbs = append(dbs,"oracle")
	// }
	// if redisStatus{
	// 	dbs = append(dbs,"redis")
	// }
	return dbs
}