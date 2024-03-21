package utils

import (
	"encoding/json"
	"os"
)

func ReadScannerMetadata() (*ScannerMetadata, error) {
	data, err := os.ReadFile(METADATA_PATH)
	if err != nil {
		return nil, err
	}
	var scannerMetadata ScannerMetadata
	err = json.Unmarshal(data, &scannerMetadata)
	if err != nil {
		return nil, err
	}
	return &scannerMetadata, nil
}

func (metadata *ScannerMetadata) SaveScannerMetadata() error {
	jsonData, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	err = os.WriteFile(METADATA_PATH, []byte(jsonData), 0644)
	if err != nil {
		return err
	}
	return nil
}

func (metadata* GcpScannerMetadata) SaveScannerMetadata()error{
	jsonData, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	err = os.WriteFile(METADATA_PATH, []byte(jsonData), 0644)
	if err != nil {
		return err
	}
	return nil
}

func (metadata* AzureScannerMetadata) SaveScannerMetadata()error{
	jsonData, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	err = os.WriteFile(METADATA_PATH, []byte(jsonData), 0644)
	if err != nil {
		return err
	}
	return nil
}

func ReadGcpScannerMetadata() (*GcpScannerMetadata, error) {
	data, err := os.ReadFile(METADATA_PATH)
	if err != nil {
		return nil, err
	}
	var gcpScannerMetadata GcpScannerMetadata
	err = json.Unmarshal(data, &gcpScannerMetadata)
	if err != nil {
		return nil, err
	}
	return &gcpScannerMetadata, nil
}

func ReadAzureScannerMetadata()(*AzureScannerMetadata,error){
	data, err := os.ReadFile(METADATA_PATH)
	if err != nil {
		return nil, err
	}
	var azureScannerMetadata AzureScannerMetadata
	err = json.Unmarshal(data, &azureScannerMetadata)
	if err != nil {
		return nil, err
	}
	return &azureScannerMetadata, nil
}