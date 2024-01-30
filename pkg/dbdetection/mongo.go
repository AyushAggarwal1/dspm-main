package dbdetection

func detectMongodService() bool {
	newStats :=  DetectRunningService("mongod.service")
	oldStats := DetectRunningService("mongodb.service")
	return newStats || oldStats
}

func detectMongoUsingProcessName()bool{
	return DetectRunningProcess("mongod")
}

func DetectMongo() bool {
	return (detectMongodService()||detectMongoUsingProcessName())
}
