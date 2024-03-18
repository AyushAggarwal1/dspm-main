package utils

import (
	"encoding/json"
	"os"
	"path"

	"github.com/clouddefenseai/dbscanner/cmd/scanner"
	log "github.com/sirupsen/logrus"
)

func StartCleanup() {
	scannerMetadata,err := ReadScannerMetadata()
	if err != nil{
		log.Fatal(err)
	}
	configDir := os.Getenv("DBSCANNER_CONFIGDIR")
	config, err := scanner.ReadScannerConfig(path.Join(configDir, "scanner.toml"))
	if err != nil{
		log.Error(err)
	}

	var newPostInfo PostInfo
	newPostInfo.Url = os.Getenv("CD_HOST")+config.CleanupUrl
	newPostInfo.Headers = make(map[string]string)
	postData := make(map[string]string)
	postData["requestSecret"] = scannerMetadata.RequestSecret
	postData["instanceScanInfoId"] = scannerMetadata.InstanceScanInfoId
	postData["dspmScannerInstanceName"] = scannerMetadata.InstanceName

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
		log.Fatal("Cleanup failed")
	}
}
