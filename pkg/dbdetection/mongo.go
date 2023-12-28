package dbdetection

func detectMongodService() bool {
	return DetectRunningService("mongod.service")
}

func detectMongoUsingProcessName()bool{
	return DetectRunningProcess("mongod")
}

func DetectMongo() bool {
	return (detectMongodService()||detectMongoUsingProcessName())
}
