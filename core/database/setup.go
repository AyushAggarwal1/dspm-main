package database

import (
	"os"
	"os/exec"

	log "github.com/sirupsen/logrus"
)

var MYSQL_CNF_FILES = []string{"/etc/my.cnf","/etc/mysql/my.cnf"}

func writeMySqlConf() bool {
	for _, confFile := range MYSQL_CNF_FILES {
		if _, err := os.Stat(confFile); err == nil {
			log.Info("Writing info")
			file, errFile := os.OpenFile(confFile, os.O_APPEND|os.O_WRONLY, 0644)
			if errFile == nil {
				defer file.Close()
				content := "\n[mysqld]\nskip-grant-tables\n"
				_, errWrite := file.WriteString(content)
				if errWrite == nil {
					return true
				}else{
					continue
				}
			} else {
				continue
			}
		}
	}
	return false
}

func setupMysql(){
	res := writeMySqlConf()
	if res{
		log.Info("Restarting mysql daemon")
		cmd := exec.Command("service","mysql","restart")
		err := cmd.Run()
		if err != nil{
			log.Error("Failed to restart mysql daemon")
		}else{
			log.Info("Restarted mysql daemon")
		}
	}else{
		log.Error("Failed to setup mysql")
	}
}

func SetupDatabases()error{
	setupMysql()
	return nil
}