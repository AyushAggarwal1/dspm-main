package database

import (
	"bufio"
	"fmt"
	"os"
	"path"
	"strings"

	"github.com/hdt3213/rdb/parser"
	log "github.com/sirupsen/logrus"
)

func GetRedisDumpDirectory() (string, error) {
	configPath := "/etc/redis/redis.conf"
	file, err := os.Open(configPath)
	if err != nil {
		return "", err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan(){
		line := scanner.Text()
		if strings.HasPrefix(line,"dir"){
			parts := strings.Fields(line)
			return parts[1],nil
		}
	}
	return "",fmt.Errorf("failed to get redis dump directory")
}


func GetRedisDumpPath()(string,error){
	dirPath,err := GetRedisDumpDirectory()
	if err != nil{
		return "",err
	}
	configPath := "/etc/redis/redis.conf"
	file,err := os.Open(configPath)
	if err != nil{
		return "",err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan(){
		line := scanner.Text()
		if strings.HasPrefix(line,"dbfilename"){
			parts := strings.Fields(line)
			return path.Join(dirPath,parts[1]),nil
		}
	}
	return "",fmt.Errorf("failed to get the redis dump file")
}

func ScanRedis() error {
	redisDumpPath,err := GetRedisDumpPath()
	if err != nil{
		return err
	}
	rdbFile,err := os.Open(redisDumpPath)
	if err != nil{
		return err
	}
	defer rdbFile.Close()
	decoder := parser.NewDecoder(rdbFile)
	err = decoder.Parse(func(o parser.RedisObject) bool {
		switch o.GetType() {
		case parser.StringType:
			str := o.(*parser.StringObject)
			log.Info(str.Key, str.Value)
		case parser.ListType:
			list := o.(*parser.ListObject)
			log.Info(list.Key, list.Values)
		case parser.HashType:
			hash := o.(*parser.HashObject)
			log.Info(hash.Key, hash.Hash)
		case parser.ZSetType:
			zset := o.(*parser.ZSetObject)
			log.Info(zset.Key, zset.Entries)
		case parser.StreamType:
			stream := o.(*parser.StreamObject)
			log.Info(stream.Entries, stream.Groups)
		}
		return true
	})
	if err != nil {
		return err
	}
	return nil
}
