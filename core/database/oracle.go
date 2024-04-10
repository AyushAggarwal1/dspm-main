package database

import (
	"database/sql"
	"fmt"
	"os"
	"path"

	"github.com/clouddefenseai/dbscanner/cmd/scanner"
	"github.com/clouddefenseai/dbscanner/pkg/piiscanner"
	"github.com/clouddefenseai/dbscanner/pkg/utils"
	_ "github.com/sijms/go-ora/v2"
	log "github.com/sirupsen/logrus"
)

type OracleDbCredentials struct {
	Username string
	Password string
	Server   string
	Port     string
	Sid      string // for example PDB1 , PDB2 ,etc. for container dbs, and XE for express edition
}

var systemSchemaNames = []string{
	"SYS",
	"AUDSYS",
	"SYSTEM",
	"SYSBACKUP",
	"SYSDG",
	"SYSKM",
	"SYSRAC",
	"OUTLN",
	"GSMADMIN_INTERNAL",
	"GSMUSER",
	"GSMROOTUSER",
	"DIP",
	"XS$NULL",
	"REMOTE_SCHEDULER_AGENT",
	"DBSFWUSER",
	"ORACLE_OCM",
	"SYS$UMF",
	"DGPDB_INT",
	"DBSNMP",
	"APPQOSSYS",
	"GSMCATUSER",
	"GGSYS",
	"XDB",
	"ANONYMOUS",
	"CTXSYS",
	"DVSYS",
	"MDSYS",
	"MDDATA",
	"LBACSYS",
	"DVF",
	"OPS$ORACLE",
}

func ConnectToOracleDb(pdbName string) (*sql.DB, error) {
	var creds OracleDbCredentials
	creds.Username = "SYS"
	creds.Password = "password"
	creds.Server = "localhost"
	creds.Port = "1521"
	creds.Sid = "XE"

	db, err := creds.ConnectToOracleDbUsingCredentials(pdbName)
	if err != nil {
		return nil, err
	}

	return db, nil
}

// Get all the PDBs with the CDB
func GetPortableDatabases(db *sql.DB) ([]string, error) {
	var containerNames []string
	query := "SELECT name from v$containers"
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	var name string
	for rows.Next() {
		rows.Scan(&name)
		containerNames = append(containerNames, name)
	}
	return containerNames, nil
}

func GetAllUsers(db *sql.DB) ([]string, error) {
	var userNames []string
	query := "SELECT username FROM all_users WHERE username NOT IN ('SYS', 'AUDSYS', 'SYSTEM', 'SYSBACKUP', 'SYSDG', 'SYSKM', 'SYSRAC', 'OUTLN', 'GSMADMIN_INTERNAL', 'GSMUSER', 'GSMROOTUSER', 'DIP', 'XS$NULL', 'REMOTE_SCHEDULER_AGENT', 'DBSFWUSER', 'ORACLE_OCM', 'SYS$UMF', 'DGPDB_INT', 'DBSNMP', 'APPQOSSYS', 'GSMCATUSER', 'GGSYS', 'XDB', 'ANONYMOUS', 'CTXSYS', 'DVSYS', 'MDSYS', 'MDDATA', 'LBACSYS', 'DVF', 'OPS$ORACLE')"
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	var name string
	for rows.Next() {
		rows.Scan(&name)
		userNames = append(userNames, name)
	}
	return userNames, nil
}

func GetAllTablesForUser(db *sql.DB, userName string) ([]string, error) {
	var tableNames []string
	query := fmt.Sprintf("SELECT table_name from all_tables WHERE OWNER='%s'", userName)
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	var (
		name string
	)
	for rows.Next() {
		rows.Scan(&name)
		tableNames = append(tableNames, name)
	}
	return tableNames, nil
}

func GetPreferredPdbNames() ([]string, error) {
	var preferredPdbNames []string
	db, err := ConnectToOracleDb("")
	defer db.Close()

	if err != nil {
		return nil, err
	}
	systemPdbNames := make(map[string]bool)
	systemPdbNames["PDB$SEED"] = true
	systemPdbNames["CDB$ROOT"] = true

	pdbNames, err := GetPortableDatabases(db)
	if err != nil {
		return nil, err
	}
	for _, pdbName := range pdbNames {
		if !systemPdbNames[pdbName] {
			preferredPdbNames = append(preferredPdbNames, pdbName)
		}
	}
	return preferredPdbNames, nil
}

func OpenAllPortableDatabases() error {
	db, err := ConnectToOracleDb("")
	if err != nil {
		return err
	}
	pdbNames, err := GetPreferredPdbNames()
	if err != nil {
		return err
	}
	for _, pdbName := range pdbNames {
		log.Info("Trying to open the pluggable database ", pdbName)
		query := fmt.Sprintf("ALTER PLUGGABLE DATABASE %s OPEN", pdbName)
		db.Exec(query)
	}
	return nil
}
func ScanOracle() error {
	err := OpenAllPortableDatabases()
	if err != nil {
		return err
	}
	pdbNames, err := GetPreferredPdbNames()
	if err != nil {
		return err
	}
	for _, pdbName := range pdbNames {
		db, err := ConnectToOracleDb(pdbName)
		if err != nil {
			return err
		}
		users, err := GetAllUsers(db)
		if err != nil {
			return err
		}
		for _, userName := range users {
			tables, err := GetAllTablesForUser(db, userName)
			if err != nil {
				log.Error(err)
				continue
			}
			for _, tableName := range tables {
				message := fmt.Sprintf("Starting PIIdata Scan for PDB: %s | User: %s | Table: %s", pdbName, userName, tableName)
				log.Info(message)
				if err = scanPiiData(db, userName, tableName); err != nil {
					log.Error(err)
				}
			}
		}
		db.Close()
	}
	return nil
}

func scanPiiData(db *sql.DB, userName, tableName string) error {
	configDir := os.Getenv("DBSCANNER_CONFIGDIR")
	rulesPath := path.Join(configDir, "rules.toml")
	rules := scanner.ReadDetectionRules(rulesPath)

	query := fmt.Sprintf("SELECT * FROM %s.%s", userName, tableName)
	log.Info(query)
	rows, err := db.Query(query)
	if err != nil {
		return err
	}
	columnNames, err := rows.Columns()
	if err != nil {
		return err
	}
	scanArgs := make([]interface{},len(columnNames))
	values := make([]string,len(columnNames))
	for i := range values {
        scanArgs[i] = &values[i]
    }
	for rows.Next() {
		err := rows.Scan(scanArgs...)
		if err != nil{
			return err
		}
	}
	for _,value := range values{
		matchingRule := piiscanner.DetectPiiString(value, rules)
		if matchingRule != nil{
			maskedString := utils.MaskString(value)
			log.Info(maskedString)
		}
	}
	return nil
}
func (creds *OracleDbCredentials) ConnectToOracleDbUsingCredentials(pdbName string) (*sql.DB, error) {
	var connectionString string
	if pdbName == "" {
		connectionString = "oracle://" + creds.Username + ":" + creds.Password + "@" + creds.Server + ":" + creds.Port + "/" + creds.Sid
	} else {
		connectionString = "oracle://" + creds.Username + ":" + creds.Password + "@" + creds.Server + ":" + creds.Port + "/" + pdbName
	}

	db, err := sql.Open("oracle", connectionString)
	if err != nil {
		return nil, err
	}
	err = db.Ping()
	if err != nil {
		return nil, err
	}
	return db, nil
}