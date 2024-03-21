package utils

import (
	"encoding/json"
	"os"
	"path"

	"github.com/clouddefenseai/dbscanner/cmd/scanner"
	log "github.com/sirupsen/logrus"
)

func StartCleanup() {
	configDir := os.Getenv("DBSCANNER_CONFIGDIR")
	cloudEnv := os.Getenv("CLOUD_ENV")
	config, err := scanner.ReadScannerConfig(path.Join(configDir, "scanner.toml"))
	if err != nil{
		log.Error(err)
	}

	var newPostInfo PostInfo
	newPostInfo.Url = os.Getenv("CD_HOST")+config.CleanupUrl
	newPostInfo.Headers = make(map[string]string)
	postData := make(map[string]string)
	
	if cloudEnv == "AWS"{
		scannerMetadata,_ := ReadScannerMetadata()
		postData["requestSecret"] = scannerMetadata.RequestSecret
		postData["instanceScanInfoId"] = scannerMetadata.InstanceScanInfoId
		postData["dspmScannerInstanceName"] = scannerMetadata.InstanceName
	}else if cloudEnv == "GCP"{
		gcpScannerMetadata,_ := ReadGcpScannerMetadata()
		postData["requestSecret"] = gcpScannerMetadata.RequestSecret
		postData["computeMachineScanInfoId"] = gcpScannerMetadata.InstanceScanInfoId
		postData["dspmScannerInstanceName"] = gcpScannerMetadata.DspmScannerInstanceName
	}else if cloudEnv == "Azure"{
		azureScannerMetadata,_ := ReadAzureScannerMetadata()
		postData["requestSecret"] = azureScannerMetadata.RequestSecret
		postData["azureInstanceScanInfoId"] = azureScannerMetadata.InstanceScanInfoId
		postData["dspmScannerVmName"] = azureScannerMetadata.DspmScannerInstanceName
	}else{
		log.Fatal("Incorrect cloud env. Must be AWS/GCP/Azure")
	}

	postDataBytes, err := json.Marshal(postData)

	if err != nil {
		log.Fatal(err)
	}
	newPostInfo.RequestBody = postDataBytes
	resp, err := newPostInfo.CreatePostRequest()
	if err != nil{
		log.Fatal(err)
	}
	if resp.StatusCode != 200{
		log.Info(resp.StatusCode)
		log.Fatal("Cleanup failed")
	}
}
