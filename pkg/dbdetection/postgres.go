package dbdetection


func DetectPostgresUsingProcessName() bool {
	return DetectProcess("postgres")
}
