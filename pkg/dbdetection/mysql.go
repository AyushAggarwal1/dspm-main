package dbdetection

func DetectMysqlUsingProcessName()bool{
	return DetectProcess("mysqld")
}