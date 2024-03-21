package utils

const CD_API_URL = "http://127.0.0.1:9000/"

// Path to save the request-secret and instanceScanInfoId as a JSON Object
const METADATA_PATH = "/tmp/cdinfo.json"

type ScannerMetadata struct {
	RequestSecret      string `json:"request_secret"`
	InstanceScanInfoId string `json:"instance_scan_info_id"`
	InstanceName       string `json:"instance_name"`
}

type GcpScannerMetadata struct {
	InstanceScanInfoId string `json:"instanceScanInfoId"`
	RequestSecret string `json:"requestSecret"`
	DspmScannerInstanceName string `json:"dspmScannerInstanceName"`
}

type AzureScannerMetadata struct{
	InstanceScanInfoId string `json:"instanceScanInfoId"`
	RequestSecret string `json:"requestSecret"`
	DspmScannerInstanceName string `json:"dspmScannerInstanceName"`
}
