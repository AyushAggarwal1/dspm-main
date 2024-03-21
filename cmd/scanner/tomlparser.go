package scanner

import (
	"github.com/BurntSushi/toml"
	log "github.com/sirupsen/logrus"
	"os"
)

type DetectionRule struct {
	Name        string
	Description string
	Regex       string
	Keywords    []string
}

type Rules struct {
	Rules []DetectionRule `toml:"rules"`
}

type ScannerConfig struct{
	Samplesize int `toml:"samplesize"`
	SamplingCounter int `toml:"sampling_counter"`
	PostgreSqlUser string `toml:"postgresql_user"`
	PostgreSqlPass string `toml:"postgresql_password"`
	PostgreSqlPort int `toml:"postgresql_port"`
	RowCounter int `toml:"rdbms_rowcounter"`
	MySQLUser       string `toml:"mysql_user"`
	MySQLPass       string `toml:"mysql_password"`
	MySQLHost       string `toml:"mysql_host"`
	MySQLPort       int    `toml:"mysql_port"`
	CollectorUrl    string `toml:"collector_url"`
	DbStatusUrl		string `toml:"dbstatus_url"`
	CleanupUrl  	string `toml:"cleanup_url"`
	GcpDbStatusUrl string `toml:"gcp_dbstatus_url"`
	GcpCleanupUrl string `toml:"gcp_cleanup_url"`
	GcpCollectorUrl string `toml:"gcp_collector_url"`
	AzureDbStatusUrl string `toml:"azure_dbstatus_url"`
	AzureCleanupUrl string `toml:"azure_cleanup_url"`
	AzureCollectorUrl string `toml:"azure_collector_url"`
}

func ReadDetectionRules(path string)*Rules {
	tomlData, err := os.ReadFile(path)
	rules := new(Rules)
	if err != nil {
		log.Error(err.Error())
		os.Exit(1)
	}
	if err = toml.Unmarshal(tomlData, rules); err != nil {
		log.Error(err.Error())
		os.Exit(1)
	}
	return rules
}

func ReadScannerConfig(path string)(*ScannerConfig,error){
	tomlData,err := os.ReadFile(path)
	if err != nil{
		return nil,err
	}
	config := new(ScannerConfig)
	_,err = toml.Decode(string(tomlData),config)
	if err != nil{
		return nil,err
	}
	return config,nil
}
