package database

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"github.com/clouddefenseai/dbscanner/pkg/dbdetection"
	"github.com/getsentry/sentry-go"
	log "github.com/sirupsen/logrus"
)

var MYSQL_CNF_FILES = []string{"/etc/my.cnf", "/etc/mysql/my.cnf", "/etc/mysql/mysql.cnf"}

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
				} else {
					continue
				}
			} else {
				continue
			}
		}
	}
	return false
}

func setupMysql() error {
	res := writeMySqlConf()
	if res {
		log.Info("Restarting mysql daemon")
		cmd := exec.Command("service", "mysql", "restart")
		err := cmd.Run()
		if err != nil {
			return err
		} else {
			log.Info("Restarted mysql daemon")
		}
	} else {
		return fmt.Errorf("failed to setup mySQL")
	}
	return nil
}

func getPostgreSqlDefaultUser() (string, error) {
	searchDir := "/etc/postgresql/"
	fileInfo, err := os.Stat(searchDir)
	if err != nil {
		return "", err
	}
	uid := fileInfo.Sys().(*syscall.Stat_t).Uid
	user, userErr := user.LookupId(fmt.Sprint(uid))
	if userErr != nil {
		return "", userErr
	}
	return user.Username, nil
}

func getPostgreSqlConfigDir() (string, error) {
	searchDir := "/etc/postgresql/"
	dir, err := os.Open(searchDir)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	fileInfos, err := dir.ReadDir(0)
	if err != nil {
		return "", err
	}
	for _, fileInfo := range fileInfos {
		if len(fileInfo.Name()) > 0 {
			filePath := path.Join(searchDir, fileInfo.Name())
			return filePath, nil
		}
	}
	return "", nil
}

func GetHBAFilePath(confPath string) (string, error) {
	file, err := os.Open(confPath)
	if err != nil {
		return "", fmt.Errorf("error opening postgresql.conf: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		re := regexp.MustCompile(`^\s*hba_file\s*=\s*(.*)`)
		matches := re.FindStringSubmatch(line)
		if len(matches) > 1 {
			return matches[1], nil
		}
	}

	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("error reading postgresql.conf: %w", err)
	}

	return "", fmt.Errorf("hba_file property not found in postgresql.conf")
}

func getMongoDBPath(configFilePath string) (string, error) {
	configFile, err := os.Open(configFilePath)
	if err != nil {
		return "", fmt.Errorf("error opening MongoDB configuration file: %v", err)
	}
	defer configFile.Close()

	var dbPath string
	scanner := bufio.NewScanner(configFile)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(strings.ToLower(line), "dbpath") {
			var parts []string
			parts = strings.SplitN(line, ":", 2)
			if len(parts) == 1 {
				parts = strings.SplitN(line, "=", 2)
			}
			// For older versions: dbpath=/var/lib/mongodb
			// For newer versions: dbpath:/var/lib/mongodb
			if len(parts) == 2 {
				dbPath = strings.TrimSpace(parts[1])
				break
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("error reading MongoDB configuration file: %v", err)
	}

	return dbPath, nil
}

func setupMongodb() error {
	mongoConfigs := []string{"/etc/mongodb.conf", "/etc/mongodb.conf"}
	var mongoDbStoragePath string
	var err error
	for _, mongoConfig := range mongoConfigs {
		_, err = os.Stat(mongoConfig)
		if err != nil {
			continue
		}
		mongoDbStoragePath, _ = getMongoDBPath(mongoConfig)
		log.Info("mongo storage path ", mongoDbStoragePath)
	}

	if mongoDbStoragePath == "" {
		return fmt.Errorf("failed to setup mongodb")
	}

	log.Info("Shutting down and restarting mongod daemon")

	stopCmd := exec.Command("mongod", "--shutdown")
	stopCmd.Run()

	log.Info("Detected mongodb storage path at ", mongoDbStoragePath)

	args := []string{"--dbpath", mongoDbStoragePath, "--noauth", "--port", "27017"}
	startCmd := exec.Command("mongod", args...)
	startCmd.Stdout = nil
	startCmd.Stderr = nil

	if err := startCmd.Start(); err != nil {
		return err
	}

	return nil
}

func setupPostgreSql() (string, error) {
	log.Info("Setting up PostgreSQL")
	username, err := getPostgreSqlDefaultUser()
	if err != nil {
		return "", err
	}
	log.Info("Username: ", username)
	configDir, err := getPostgreSqlConfigDir()
	if err != nil {
		return "", err
	}
	postgreSqlConf := path.Join(configDir, "main/postgresql.conf")
	file, err := os.OpenFile(postgreSqlConf, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return "", err
	}
	defer file.Close()
	content := "\nhba_file = '/dbscanner_hba.conf'"
	_, err = file.WriteString(content)
	if err != nil {
		return "", err
	}
	authConfOptions := `
	local   all             all                                     trust
	host    all             all             127.0.0.1/32            trust
	host    all             all             ::1/128                 trust
	`
	hbaFile, err := os.OpenFile("/dbscanner_hba.conf", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return "", err
	}
	defer hbaFile.Close()
	_, err = hbaFile.WriteString(authConfOptions)
	if err != nil {
		return "", err
	}
	command := "chown"
	args := []string{fmt.Sprintf("%s:%s", username, username), "/dbscanner_hba.conf"}
	cmd := exec.Command(command, args...)
	err = cmd.Run()
	if err != nil {
		return "", err
	}

	log.Info("Restarting postgresql daemon")
	cmd = exec.Command("service", "postgresql", "stop")
	err = cmd.Run()
	if err != nil {
		return "", err
	}
	cmd = exec.Command("service", "postgresql", "start")
	err = cmd.Run()
	if err != nil {
		return "", err
	}
	return "", nil
}

func GetSqlPlusPath() (string, error) {
	lookupDirectories := []string{"/u01/app/oracle"}
	for _, directory := range lookupDirectories {
		cmd := exec.Command("find", directory, "-type", "f", "-name", "sqlplus")
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		log.Info(cmd)
		cmd.Run()

		out := stdout.String()
		if len(out) > 0 {
			out = strings.ReplaceAll(out, "\n", "")
			return out, nil
		}
	}
	return "", fmt.Errorf("failed to fetch file")
}

func IsFile(path string) (bool, error) {
	fileInfo, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	return !fileInfo.IsDir(), nil
}

func SetEnvVars() ([]string,error) {
	directory := "/home/oracle"
	profilePath := filepath.Join(directory, ".bash_profile")
	file, err := os.Open(profilePath)
	if err != nil {
		return nil,err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var exportLines []string

	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "export ") && strings.Contains(line, "=") {
			exportLines = append(exportLines, strings.ReplaceAll(line, "export ", ""))
		}
	}
	log.Info(exportLines)
	var allCmds []string
	for _, line := range exportLines {
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key, value := parts[0], parts[1]
		currCmd := fmt.Sprintf("%s=%s",parts[0],parts[1])
		allCmds = append(allCmds,currCmd)
		err := os.Setenv(key, value)
		if err != nil {
			log.Error(err)
			return nil,err
		}
	}
	log.Info("Environment variables have been set")
	return allCmds,nil
}

func SetupOracleSql() error {
	// Login as sysdba and change the password of the SYSTEM user
	allCmds,err := SetEnvVars()
	if err != nil{
		return err
	}
	sqlplusPath, err := GetSqlPlusPath()
	if err != nil {
		return err
	}
	queries := "ALTER USER SYSTEM IDENTIFIED BY password;\n"
	queries += "ALTER USER SYS IDENTIFIED BY password;\n"
	if err := os.WriteFile("/tmp/oraclequeries.sql", []byte(queries), 0655); err != nil {
		return err
	}
	cmd := exec.Command(sqlplusPath, "/", "as", "sysdba", "@/tmp/oraclequeries.sql")
	cmd.Env = os.Environ()
	cmd.Env = append(cmd.Env,allCmds...)
	log.Info("Executing, ", cmd)
	if err := cmd.Run(); err != nil {
		log.Error(err)
		return err
	}
	return nil
}

func SetupDatabases() error {
	dbs := dbdetection.DetectAllExistingDatabases()
	err := sentry.Init(sentry.ClientOptions{
		Dsn:              "https://dd1b78ec77b5b8552ddb39550cb341c7@o1164134.ingest.us.sentry.io/4506859192254464",
		TracesSampleRate: 1.0,
	})
	if err != nil {
		log.Fatalf("sentry.Init: %s", err)
	}
	sentry.CaptureMessage("Starting to setup databases")
	for _, dbName := range dbs {
		sentry.CaptureMessage(fmt.Sprintf("Found the database: %s", dbName))
		if dbName == "mysql" {
			err := setupMysql()
			if err != nil {
				message := fmt.Errorf("SetupDatabases(mysql): %s", err)
				sentry.CaptureException(message)
				log.Error(message)
				return message
			} else {
				message := "Started MySQL daemon"
				log.Info(message)
				sentry.CaptureMessage(message)
			}
		} else if dbName == "postgresql" {
			_, err := setupPostgreSql()
			if err != nil {
				message := fmt.Errorf("SetupDatabases(postgres): %s", err)
				log.Error(message)
				sentry.CaptureException(message)
				return message
			} else {
				message := "Started PostgreSQL daemon"
				log.Info(message)
				sentry.CaptureMessage(message)
			}
		} else if dbName == "mongodb" {
			err := setupMongodb()
			if err != nil {
				message := fmt.Errorf("SetupDatabase(mongodb): %s", err)
				log.Error(message)
				sentry.CaptureException(message)
				return message
			} else {
				message := "Started MongoDB daemon"
				log.Info(message)
				sentry.CaptureMessage(message)
			}
		} 
		// else if dbName == "oracle" {
		// 	err := SetupOracleSql()
		// 	if err != nil {
		// 		message := fmt.Errorf("SetupDatabase(oracle): %s", err)
		// 		log.Error(message)
		// 		sentry.CaptureException(message)
		// 		return message
		// 	}
		// }
	}
	return nil
}
