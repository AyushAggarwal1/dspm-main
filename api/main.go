package api

func RunDbScannerApiServer(port string){
	if port!=""{
		port = ":"+port
	}else{
		port = DEFAULT_DBSCANNER_PORT
	}
	router := InitFiberRouter()
	router.Listen(port)
}