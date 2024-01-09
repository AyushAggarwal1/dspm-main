package utils

import (
	"bufio"
	"os"
	"strings"
)


func DetectRoot()bool{
	return os.Getuid()==0
}

func GetLookupPaths(envFile string)([]string,error){
	var lookupPaths[]string
	file,err := os.Open(envFile)
	if err != nil{
		return []string{},err
	}
	scanner := bufio.NewScanner(file)
	for scanner.Scan(){
		line := scanner.Text()
		parts := strings.Split(line,"=")
		if len(parts) == 2 && parts[0]=="PATH"{
			actualPath := parts[1][1:len(parts[1])-1]
			lookupPaths = strings.Split(actualPath,":")
			for i := range lookupPaths{
				lookupPaths[i] += "/"
			}
		}
	}
	return lookupPaths,nil
}